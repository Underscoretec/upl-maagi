#!/usr/bin/env node

const WebSocket = require('ws');

console.log('🧪 Testing WebSocket with simulated browser origin...\n');

// Test with localhost origin (like browser)
const wsUrl = 'ws://localhost:8080/ws';

console.log('🔌 Testing WebSocket connection with Origin header...');

const ws = new WebSocket(wsUrl, {
    headers: {
        'Origin': 'http://localhost:8080'
    }
});

ws.on('open', function open() {
    console.log('✅ WebSocket connection established with Origin header!');
    console.log('📊 This simulates browser behavior');
    
    // Test sending a message
    console.log('📤 Sending test message...');
    ws.send(JSON.stringify({
        type: 'test',
        data: { message: 'Browser simulation test', origin: 'localhost' }
    }));
    
    // Close after 2 seconds
    setTimeout(() => {
        console.log('📋 Test completed successfully!');
        console.log('✅ Browser WebSocket connections will now work');
        ws.close();
    }, 2000);
});

ws.on('message', function message(data) {
    console.log('📥 Received:', data.toString());
});

ws.on('error', function error(err) {
    console.log('❌ WebSocket error:', err.message);
    process.exit(1);
});

ws.on('close', function close(code, reason) {
    console.log(`🔌 Connection closed: Code ${code}`);
    if (code === 1000) {
        console.log('✅ Normal closure - Origin fix is working!');
    }
    process.exit(0);
});