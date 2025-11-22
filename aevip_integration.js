/**
 * AevIP JavaScript Integration Module
 *
 * Provides a JavaScript interface to interact with AevIP (Aevov Internet Protocol)
 * through the Go bridge server.
 *
 * Usage:
 *   const aevip = new AevIPClient('http://localhost:9090');
 *   await aevip.connect('localhost:8080', 'my-client-1');
 *   await aevip.send(1, 'Hello, AevIP!');
 *   const data = await aevip.receive(1);
 *   await aevip.disconnect();
 */

class AevIPClient {
    /**
     * Create a new AevIP client
     * @param {string} bridgeURL - URL of the AevIP bridge server
     */
    constructor(bridgeURL) {
        this.bridgeURL = bridgeURL;
        this.clientId = null;
        this.sessionId = null;
        this.ws = null;
        this.eventHandlers = {};
    }

    /**
     * Connect to an AevIP server
     * @param {string} serverAddr - Address of the AevIP server (e.g., 'localhost:8080')
     * @param {string} clientId - Unique client identifier
     * @param {boolean} preferUdp - Prefer UDP transport (default: true)
     * @returns {Promise<Object>} Connection result
     */
    async connect(serverAddr, clientId, preferUdp = true) {
        const response = await fetch(`${this.bridgeURL}/api/connect`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({
                serverAddr,
                clientId,
                preferUdp
            })
        });

        if (!response.ok) {
            throw new Error(`Failed to connect: ${response.statusText}`);
        }

        const result = await response.json();
        this.clientId = clientId;
        this.sessionId = result.sessionId;

        console.log(`[AevIP] Connected: Session ${this.sessionId}`);
        return result;
    }

    /**
     * Disconnect from the server
     * @returns {Promise<Object>} Disconnect result
     */
    async disconnect() {
        if (!this.clientId) {
            throw new Error('Not connected');
        }

        if (this.ws) {
            this.ws.close();
            this.ws = null;
        }

        const response = await fetch(`${this.bridgeURL}/api/disconnect`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ clientId: this.clientId })
        });

        if (!response.ok) {
            throw new Error(`Failed to disconnect: ${response.statusText}`);
        }

        const result = await response.json();
        this.clientId = null;
        this.sessionId = null;

        console.log('[AevIP] Disconnected');
        return result;
    }

    /**
     * Send data on a channel
     * @param {number} channelId - Channel ID
     * @param {string|Object} data - Data to send (will be stringified if object)
     * @returns {Promise<Object>} Send result
     */
    async send(channelId, data) {
        if (!this.clientId) {
            throw new Error('Not connected');
        }

        const dataStr = typeof data === 'string' ? data : JSON.stringify(data);

        const response = await fetch(`${this.bridgeURL}/api/send`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({
                clientId: this.clientId,
                channelId,
                data: dataStr
            })
        });

        if (!response.ok) {
            throw new Error(`Failed to send: ${response.statusText}`);
        }

        return await response.json();
    }

    /**
     * Get bridge status
     * @returns {Promise<Object>} Status information
     */
    async getStatus() {
        const response = await fetch(`${this.bridgeURL}/api/status`);
        if (!response.ok) {
            throw new Error(`Failed to get status: ${response.statusText}`);
        }
        return await response.json();
    }

    /**
     * Get all active sessions
     * @returns {Promise<Array>} List of active sessions
     */
    async getSessions() {
        const response = await fetch(`${this.bridgeURL}/api/sessions`);
        if (!response.ok) {
            throw new Error(`Failed to get sessions: ${response.statusText}`);
        }
        return await response.json();
    }

    /**
     * Connect via WebSocket for real-time communication
     * @returns {Promise<WebSocket>} WebSocket connection
     */
    async connectWebSocket() {
        if (!this.clientId) {
            throw new Error('Must connect first before opening WebSocket');
        }

        return new Promise((resolve, reject) => {
            const wsURL = this.bridgeURL.replace('http://', 'ws://').replace('https://', 'wss://');
            this.ws = new WebSocket(`${wsURL}/ws`);

            this.ws.onopen = () => {
                // Send init message
                this.ws.send(JSON.stringify({
                    type: 'init',
                    clientId: this.clientId
                }));
            };

            this.ws.onmessage = (event) => {
                const msg = JSON.parse(event.data);

                if (msg.type === 'ready') {
                    console.log('[AevIP] WebSocket ready');
                    resolve(this.ws);
                } else if (msg.type === 'data') {
                    this._triggerEvent('data', {
                        channelId: msg.channelId,
                        data: msg.data
                    });
                } else if (msg.type === 'error') {
                    this._triggerEvent('error', msg.error);
                }
            };

            this.ws.onerror = (error) => {
                console.error('[AevIP] WebSocket error:', error);
                reject(error);
            };

            this.ws.onclose = () => {
                console.log('[AevIP] WebSocket closed');
                this._triggerEvent('close');
            };
        });
    }

    /**
     * Send data via WebSocket
     * @param {number} channelId - Channel ID
     * @param {string|Object} data - Data to send
     */
    sendWS(channelId, data) {
        if (!this.ws || this.ws.readyState !== WebSocket.OPEN) {
            throw new Error('WebSocket not connected');
        }

        const dataStr = typeof data === 'string' ? data : JSON.stringify(data);

        this.ws.send(JSON.stringify({
            type: 'send',
            channelId,
            data: dataStr
        }));
    }

    /**
     * Receive data via WebSocket
     * @param {number} channelId - Channel ID
     */
    receiveWS(channelId) {
        if (!this.ws || this.ws.readyState !== WebSocket.OPEN) {
            throw new Error('WebSocket not connected');
        }

        this.ws.send(JSON.stringify({
            type: 'receive',
            channelId
        }));
    }

    /**
     * Register an event handler
     * @param {string} event - Event name ('data', 'error', 'close')
     * @param {Function} handler - Event handler function
     */
    on(event, handler) {
        if (!this.eventHandlers[event]) {
            this.eventHandlers[event] = [];
        }
        this.eventHandlers[event].push(handler);
    }

    /**
     * Remove an event handler
     * @param {string} event - Event name
     * @param {Function} handler - Event handler function
     */
    off(event, handler) {
        if (!this.eventHandlers[event]) return;
        this.eventHandlers[event] = this.eventHandlers[event].filter(h => h !== handler);
    }

    /**
     * Trigger an event
     * @private
     */
    _triggerEvent(event, data) {
        if (!this.eventHandlers[event]) return;
        for (const handler of this.eventHandlers[event]) {
            try {
                handler(data);
            } catch (err) {
                console.error(`[AevIP] Error in ${event} handler:`, err);
            }
        }
    }
}

// Export for different module systems
if (typeof module !== 'undefined' && module.exports) {
    module.exports = AevIPClient;
}
if (typeof window !== 'undefined') {
    window.AevIPClient = AevIPClient;
}

// Example usage for Aevov integration
if (typeof AevovSystemInit !== 'undefined') {
    // Auto-integrate with Aevov if available
    AevovSystemInit.registerProtocol('aevip', {
        name: 'AevIP',
        version: '1.0.0',
        description: 'Resilient Internet Protocol for Aevov',
        createClient: (config) => new AevIPClient(config.bridgeURL || 'http://localhost:9090')
    });
}
