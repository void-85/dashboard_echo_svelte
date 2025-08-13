<script>
    import { onMount, onDestroy } from 'svelte';
    import { WebSocketClient } from './lib/websocket.js';
    import ChartView from './components/ChartView.svelte';
    import MapView from './components/MapView.svelte';

    let wsClient;
    let chartData = [];
    let locations = [];
    let isConnected = false;
    let status = 'Connecting...';

    onMount(() => {
        // Connect to WebSocket
        wsClient = new WebSocketClient('ws://localhost:8080/ws');
        
        wsClient.on('connected', () => {
            isConnected = true;
            status = 'Connected';
        });

        wsClient.on('disconnected', () => {
            isConnected = false;
            status = 'Disconnected';
        });

        wsClient.on('error', (error) => {
            status = `Error: ${error.message}`;
        });

        wsClient.on('chart_data', (data) => {
            // Add new data point and keep last 20 points
            chartData = [...chartData, data].slice(-20);
        });

        wsClient.on('location_data', (data) => {
            locations = data;
        });

        wsClient.connect();
    });

    onDestroy(() => {
        if (wsClient) {
            wsClient.disconnect();
        }
    });

    function reconnect() {
        if (wsClient) {
            wsClient.disconnect();
            setTimeout(() => wsClient.connect(), 1000);
        }
    }
</script>

<div class="app">
    <header>
        <h1>Real-time Dashboard</h1>
        <div class="status-bar">
            <span class:connected={isConnected} class:disconnected={!isConnected}>
                {status}
            </span>
            <button on:click={reconnect} disabled={isConnected}>
                {isConnected ? 'Connected' : 'Reconnect'}
            </button>
        </div>
    </header>

    <main>
        <ChartView {chartData} />
        <MapView {locations} />
    </main>
</div>

<style>
    .app {
        max-width: 1200px;
        margin: 0 auto;
        padding: 20px;
        font-family: Arial, sans-serif;
    }

    header {
        display: flex;
        justify-content: space-between;
        align-items: center;
        margin-bottom: 30px;
        padding-bottom: 20px;
        border-bottom: 2px solid #eee;
    }

    .status-bar {
        display: flex;
        align-items: center;
        gap: 10px;
    }

    .connected {
        color: green;
        font-weight: bold;
    }

    .disconnected {
        color: red;
        font-weight: bold;
    }

    button {
        padding: 8px 16px;
        background-color: #007bff;
        color: white;
        border: none;
        border-radius: 4px;
        cursor: pointer;
    }

    button:disabled {
        background-color: #6c757d;
        cursor: not-allowed;
    }

    main {
        display: grid;
        gap: 20px;
    }
</style>