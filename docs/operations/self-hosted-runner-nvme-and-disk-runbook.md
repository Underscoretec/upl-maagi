# Self-hosted runner — NVMe boot + disk hygiene runbook

**Scope:** the Raspberry Pi 5 self-hosted GitHub Actions runners (`rpi5-01`, `rpi5-02`, …) that run the `self-hosted` jobs in `deploy-vps-self-hosted.yml` / `deploy-vps-v2.yml` (unit + `make test-integration-docker`). These hosts run Docker-based integration tests (testcontainers) and some also host staging.

**Hardware shape:** boot media = eMMC/SD (`/dev/mmcblk0`, ~117 GB); plus a PCIe M.2 **NVMe** (`/dev/nvme0n1`, ~1 TB). Goal: boot from the NVMe (capacity + speed + spare the eMMC from write-wear).

**Conventions:** commands are prefixed with the host they run on (e.g. `rpi5-02 $`). No secrets in this doc. Run everything over SSH on the runner — not from a dev/CI checkout.

---

## A. Boot the whole OS from NVMe

`config.txt` does **not** control this. Two things do: the bootloader **EEPROM boot order**, and the NVMe actually **containing a bootable OS**. A blank NVMe (no partitions/filesystem) is why a Pi silently falls back to booting the SD/eMMC.

### A.1 Confirm the NVMe is detected
```bash
rpi5-02 $ lsblk -o NAME,SIZE,TYPE,FSTYPE,MOUNTPOINT   # expect nvme0n1 ~931G
rpi5-02 $ lspci | grep -i -E 'nvme|non-volatile'      # PCIe enumeration
```
If `nvme0n1` is absent, it's a PCIe/HAT/firmware issue (reseat the HAT; `sudo rpi-eeprom-update`; check `sudo dmesg | grep -iE 'nvme|pcie'`). If it's present but has **no FSTYPE/partitions**, it's simply blank — continue.

### A.2 Set the EEPROM boot order (NVMe first, SD fallback)
```bash
rpi5-02 $ rpi-eeprom-config                 # inspect current BOOT_ORDER
rpi5-02 $ sudo rpi-eeprom-update            # ensure firmware is current
rpi5-02 $ sudo rpi-eeprom-config --edit     # set the line below, then save
```
```
BOOT_ORDER=0xf416
```
`BOOT_ORDER` nibbles are read **right-to-left**: `6`=NVMe, `1`=SD, `4`=USB-MSD, `f`=restart-loop. So `0xf416` = try **NVMe → SD → USB → restart**. (A value like `0xf461` is SD-first, which makes the Pi boot the SD whenever it's inserted — a common cause of "it reverted to SD".)

### A.3 Put the OS on the NVMe (clone the running system)
Cloning preserves the configured runner; it partitions/formats the blank NVMe and rewrites `fstab` + `cmdline.txt` PARTUUIDs to point at the NVMe.
```bash
rpi5-02 $ sudo apt install -y git
rpi5-02 $ git clone https://github.com/geerlingguy/rpi-clone.git && cd rpi-clone
rpi5-02 $ sudo cp rpi-clone rpi-clone-setup /usr/local/sbin
rpi5-02 $ sudo rpi-clone nvme0n1            # clones running / to the NVMe
```
(Desktop alternative: **Accessories → SD Card Copier** / `piclone`, copy SD → NVMe.)

### A.4 Reboot and verify
```bash
rpi5-02 $ sudo reboot
rpi5-02 $ findmnt /                          # SOURCE must be /dev/nvme0n1p2
rpi5-02 $ lsblk -o NAME,SIZE,FSTYPE,MOUNTPOINT
rpi5-02 $ df -h /                            # now ~916G
```
Leave the SD inserted as a fallback (boot order falls back to it if the NVMe ever fails), or wipe it later.

### A.5 SSD housekeeping
```bash
rpi5-02 $ sudo systemctl enable --now fstrim.timer   # periodic TRIM
```
Optional throughput (DRAM-less drives benefit; test stability): add `dtparam=pciex1_gen=3` to `/boot/firmware/config.txt` and reboot.

> **If you are NOT booting from NVMe** (NVMe mounted at `/mnt/nvme` instead): move just Docker's storage onto it — see B.4. Once the whole root is on NVMe (A.1–A.4), that step is unnecessary.

---

## B. Docker disk hygiene (the testcontainers volume leak)

### B.1 Why volumes leak here
Integration tests run with `TESTCONTAINERS_RYUK_DISABLED=true` **on purpose** — `internal/shared/integration_tests/testbed.go` needs the migrate-once base container to outlive the per-test builder, so Ryuk (the auto-reaper) must stay off. The side effect: per-run `postgres` **data volumes are not auto-removed**. On a **persistent** self-hosted runner they accumulate every deploy until the disk is full (observed once: ~78 GB across ~96 orphaned volumes, 100% full).

`docker system prune` alone does **not** help — it skips volumes by design. The space is in **unused volumes**.

### B.2 Diagnose
```bash
rpi5-02 $ docker system df                   # watch the "Local Volumes / RECLAIMABLE" row
rpi5-02 $ docker system df -v | sed -n '/Local Volumes/,$p' | head -40   # per-volume
rpi5-02 $ docker ps                          # ensure no CI job is mid-run before pruning
```

### B.3 Reclaim
```bash
rpi5-02 $ docker volume prune -af            # all volumes not used by a running container
rpi5-02 $ docker system df                   # confirm reclaimed
```
> ⚠ On a host that also runs **staging**: a running container's volume is protected, but a staging DB volume that is **stopped mid-deploy** would be eligible for prune. Confirm the staging DB container is running (`docker ps | grep postgres`) and note its volume name before pruning; otherwise delete only `dangling=true` volumes:
> ```bash
> rpi5-02 $ docker volume ls -qf dangling=true | xargs -r docker volume rm
> ```

### B.4 Move Docker storage to NVMe (only if NOT booting from NVMe)
```bash
rpi5-02 $ sudo systemctl stop docker docker.socket
rpi5-02 $ sudo mkdir -p /mnt/nvme/docker
rpi5-02 $ sudo rsync -aP /var/lib/docker/ /mnt/nvme/docker/
rpi5-02 $ printf '{\n  "data-root": "/mnt/nvme/docker"\n}\n' | sudo tee /etc/docker/daemon.json
rpi5-02 $ sudo systemctl start docker
rpi5-02 $ docker info | grep -i 'docker root dir'   # → /mnt/nvme/docker
```

### B.5 Prevention (the permanent fix)
- **CI post-job reap** (PR #1248): the self-hosted workflows run, after the integration step, with `if: always()`:
  ```yaml
  - name: Reap leaked test containers/volumes (self-hosted)
    if: always()
    run: |
      docker container prune -f || true
      docker volume prune -af || true
  ```
  (Do **not** re-enable Ryuk — it breaks `testbed.go`.)
- **Weekly cron** belt-and-suspenders on each runner:
  ```bash
  rpi5-02 $ (crontab -l 2>/dev/null; echo "0 4 * * 0 docker volume prune -af && docker system prune -f") | crontab -
  ```
- **Cap systemd journal**: set `SystemMaxUse=200M` in `/etc/systemd/journald.conf`.

---

## C. Disk-full emergency (quick triage)
```bash
rpi5-02 $ df -h                                      # find the full mount
rpi5-02 $ docker system df                           # usually the culprit (volumes)
rpi5-02 $ sudo du -xhd1 / 2>/dev/null | sort -rh | head -20
rpi5-02 $ sudo du -xhd1 /var/lib/docker 2>/dev/null | sort -rh | head
```
Then, in order of impact: **B.3** (volumes) → `docker builder prune -af` → `docker image prune -af` → `rm -f ~/actions-runner/_diag/*.log` → `sudo journalctl --vacuum-size=100M` → `sudo apt-get clean` → `sudo rm -rf /tmp/*`.

---

## Fleet checklist
- [ ] Booting from NVMe (`findmnt /` → `nvme0n1p2`), SD left as fallback.
- [ ] `BOOT_ORDER=0xf416`, firmware current (`rpi-eeprom-update`).
- [ ] `fstrim.timer` enabled.
- [ ] CI post-job reap present on the self-hosted workflows (#1248).
- [ ] Weekly prune cron + journal cap in place.

See also: `.github/workflows/deploy-vps-self-hosted.yml` (self-hosted jobs) · `internal/shared/integration_tests/testbed.go` (why Ryuk is off).
