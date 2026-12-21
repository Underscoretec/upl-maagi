"""A pool of render worker processes with a hard per-render timeout.

Each worker is a separate process that renders one document at a time. A
render that runs past the timeout is stopped by killing its worker, which is
then replaced; workers are also recycled after a fixed number of renders so
memory cannot creep. The pool size is the renderer's concurrency.
"""

from __future__ import annotations

import asyncio
import multiprocessing as mp
import os
import resource
import time
import traceback

_ctx = mp.get_context("spawn")


class Busy(Exception):
    """Every worker is busy and the waiting line is full (503)."""


class RenderTimeout(Exception):
    """The render ran past the hard timeout; its worker was killed (504)."""


class WorkerCrashed(Exception):
    """The worker died during the render (memory limit, segfault) (500)."""


class RenderFailed(Exception):
    def __init__(self, kind: str, code: str, detail: str):
        super().__init__(f"{kind} {code}: {detail}")
        self.kind, self.code, self.detail = kind, code, detail


def _worker_main(conn, memory_mb: int) -> None:
    if memory_mb > 0:
        limit = memory_mb * 1024 * 1024
        resource.setrlimit(resource.RLIMIT_AS, (limit, limit))
    from app import engines

    engines.warm()
    conn.send(("ready", os.getpid()))
    while True:
        try:
            job = conn.recv()
        except EOFError:
            return
        try:
            conn.send(("ok", engines.render(job)))
        except engines.Refused as e:
            conn.send(("refused", e.code, e.detail))
        except MemoryError:
            conn.send(("error", "memory_limit", "worker memory limit reached"))
            return  # the process may be in a bad state: let the pool replace it
        except Exception as e:  # noqa: BLE001
            conn.send(("error", "render_failed", f"{type(e).__name__}: {e}"[:500]))
            traceback.print_exc()


class _Worker:
    def __init__(self, memory_mb: int):
        self.conn, child = _ctx.Pipe()
        self.proc = _ctx.Process(target=_worker_main, args=(child, memory_mb), daemon=True)
        self.proc.start()
        child.close()
        self.renders = 0
        msg = self.conn.recv() if self.conn.poll(60) else None
        if not msg or msg[0] != "ready":
            self.kill()
            raise WorkerCrashed("worker did not start")

    def run(self, job: dict, timeout: float):
        """Blocking: send a job and wait for its result or the timeout."""
        self.conn.send(job)
        if not self.conn.poll(timeout):
            self.kill()
            raise RenderTimeout(f"render exceeded {timeout:.0f}s")
        try:
            return self.conn.recv()
        except EOFError as e:
            self.kill()
            raise WorkerCrashed("worker died during render") from e

    def alive(self) -> bool:
        return self.proc.is_alive()

    def kill(self) -> None:
        if self.proc.is_alive():
            self.proc.kill()
        self.proc.join(5)
        self.conn.close()


class RenderPool:
    def __init__(self, size: int, timeout: float, max_renders: int, memory_mb: int,
                 max_waiting: int, metrics):
        self.size, self.timeout, self.max_renders = size, timeout, max_renders
        self.memory_mb, self.max_waiting, self.metrics = memory_mb, max_waiting, metrics
        self._idle: asyncio.Queue[_Worker] = asyncio.Queue()
        self._waiting = 0
        self._busy = 0
        self.started = 0

    async def start(self) -> None:
        loop = asyncio.get_running_loop()
        workers = await asyncio.gather(
            *(loop.run_in_executor(None, _Worker, self.memory_mb) for _ in range(self.size))
        )
        for w in workers:
            self._idle.put_nowait(w)
        self.started = len(workers)

    async def _replace(self, old: _Worker | None, reason: str) -> None:
        loop = asyncio.get_running_loop()
        if old is not None:
            await loop.run_in_executor(None, old.kill)
        self.metrics.worker_restarts.labels(reason).inc()
        new = await loop.run_in_executor(None, _Worker, self.memory_mb)
        self._idle.put_nowait(new)

    def stats(self) -> dict:
        return {"size": self.size, "idle": self._idle.qsize(), "busy": self._busy, "waiting": self._waiting}

    async def render(self, job: dict) -> dict:
        if self._idle.empty() and self._waiting >= self.max_waiting:
            raise Busy("renderer full")
        self._waiting += 1
        self.metrics.waiting.set(self._waiting)
        try:
            worker = await asyncio.wait_for(self._idle.get(), timeout=self.timeout)
        except asyncio.TimeoutError as e:
            raise Busy("no worker free in time") from e
        finally:
            self._waiting -= 1
            self.metrics.waiting.set(self._waiting)

        self._busy += 1
        self.metrics.busy.set(self._busy)
        loop = asyncio.get_running_loop()
        replace_reason = None
        try:
            t0 = time.perf_counter()
            msg = await loop.run_in_executor(None, worker.run, job, self.timeout)
            worker.renders += 1
            kind = msg[0]
            if kind == "ok":
                result = msg[1]
                result["render_ms"] = (time.perf_counter() - t0) * 1000
                return result
            if kind == "error" and msg[1] == "memory_limit":
                replace_reason = "memory_limit"
            raise RenderFailed(kind, msg[1], msg[2])
        except RenderTimeout:
            replace_reason = "timeout"
            raise
        except WorkerCrashed:
            replace_reason = "crashed"
            raise
        finally:
            self._busy -= 1
            self.metrics.busy.set(self._busy)
            if replace_reason is None and not worker.alive():
                replace_reason = "crashed"
            if replace_reason is None and worker.renders >= self.max_renders:
                replace_reason = "recycled"
            if replace_reason:
                asyncio.create_task(self._replace(worker, replace_reason))
            else:
                self._idle.put_nowait(worker)
