#!/usr/bin/env node

const WebSocket = require('ws');

console.log('🔄 Testing simple WebSocket connection...\n');

const ws = new WebSocket('ws://localhost:8080/ws');

ws.on('open', function open() {
    console.log('✅ WebSocket connection opened successfully');
    
    // Send a simple test message
    ws.send(JSON.stringify({
        type: 'ping',
        data: { test: true, timestamp: Date.now() }
    }));
    
    setTimeout(() => {
        console.log('🔌 Closing connection...');
        ws.close();
    }, 3000);
});

ws.on('message', function message(data) {
    console.log('📥 Received message:', data.toString());
});

ws.on('error', function error(err) {
    console.error('❌ WebSocket error:', err.message);
    console.error('Error details:', err);
});

ws.on('close', function close(code, reason) {
    console.log(`🔌 WebSocket closed: Code ${code}, Reason: ${reason.toString()}`);
    console.log('✅ Test completed');
    process.exit(0);
});

// Timeout after 5 seconds
setTimeout(() => {
    console.log('⏰ Test timed out');
    if (ws.readyState === WebSocket.CONNECTING) {
        console.log('❌ Connection still in CONNECTING state');
    } else if (ws.readyState === WebSocket.OPEN) {
        console.log('✅ Connection is OPEN');
    } else if (ws.readyState === WebSocket.CLOSING) {
        console.log('🔄 Connection is CLOSING');
    } else if (ws.readyState === WebSocket.CLOSED) {
        console.log('🔌 Connection is CLOSED');
    }
    process.exit(1);
}, 5000);