/**
 * AEVOV-SUPERNOVA INTEGRATION
 * Connects Aevov's NLU system to the existing Supernova Forest Spirit character
 * 
 * This script integrates with:
 * - SuperNova_ForestSpirit.html (3D character with Zdog)
 * - SuperNova_mouth_orchestrator_worker.js (mouth animation)
 * - SuperNova_mouth_animation_worker.js (animation worker)
 * - SuperNova_php_worker.js (PHP-WASM for speech processing)
 * 
 * Features:
 * - Voice input (annyang) → Aevov NLU → Supernova speaks response
 * - Text input fallback
 * - Uses existing character's mouth animation system
 * - Conversational AI overlay
 * - Wake word: "Hey Supernova"
 * 
 * Load this AFTER SuperNova_ForestSpirit.html is loaded
 */

(function() {
    'use strict';

    console.log('🌟 Loading Aevov-Supernova Integration...');

    const AevovSupernova = {
        // Configuration
        config: {
            wakeWord: 'hey supernova',
            voiceEnabled: true,
            autoSpeak: true,
            useAnnyang: false,
            useSpeechRecognition: false,
            language: 'en-US',
            conversationTimeout: 60000 // 1 minute
        },

        // State
        state: {
            listening: false,
            conversationActive: false,
            lastQueryTime: null,
            recognition: null,
            annyangAvailable: false,
            supernovaReady: false
        },

        /**
         * INITIALIZE
         */
        async init() {
            console.log('⚡ Initializing Aevov-Supernova Integration...');

            // Wait for Supernova character to be ready
            await this.waitForSupernova();

            // Check speech capabilities
            this.checkSpeechSupport();

            // Create interaction overlay
            this.createOverlayUI();

            // Initialize speech recognition
            if (this.state.annyangAvailable || this.state.useSpeechRecognition) {
                this.initSpeechRecognition();
            }

            // Setup conversation timeout
            this.setupConversationTimeout();

            console.log('✅ Aevov-Supernova Integration ready!');
            
            // Announce readiness
            this.speak('Aevov integration ready. Say "Hey Supernova" to talk with me!');
        },

        /**
         * WAIT FOR SUPERNOVA CHARACTER
         */
        waitForSupernova() {
            return new Promise((resolve) => {
                const checkInterval = setInterval(() => {
                    // Check if SupernovaSpeech is available (defined in SuperNova_ForestSpirit.html)
                    if (window.SupernovaSpeech && typeof window.SupernovaSpeech.start === 'function') {
                        clearInterval(checkInterval);
                        this.state.supernovaReady = true;
                        console.log('✓ Supernova character ready');
                        resolve();
                    }
                }, 100);

                // Timeout after 10 seconds
                setTimeout(() => {
                    clearInterval(checkInterval);
                    console.warn('⚠️ Supernova character not detected after 10s');
                    resolve();
                }, 10000);
            });
        },

        /**
         * CHECK SPEECH SUPPORT
         */
        checkSpeechSupport() {
            // Check for annyang
            this.state.annyangAvailable = typeof annyang !== 'undefined';
            this.config.useAnnyang = this.state.annyangAvailable;

            // Check for SpeechRecognition
            const SpeechRecognition = window.SpeechRecognition || window.webkitSpeechRecognition;
            this.config.useSpeechRecognition = !!SpeechRecognition;

            console.log(`🎤 Annyang: ${this.state.annyangAvailable ? 'Available' : 'Not Available'}`);
            console.log(`🎤 SpeechRecognition: ${this.config.useSpeechRecognition ? 'Available' : 'Not Available'}`);
        },

        /**
         * CREATE OVERLAY UI
         */
        createOverlayUI() {
            const overlayHTML = `
                <div id="aevovSupernovaOverlay" style="position: fixed; top: 20px; left: 20px; z-index: 9999; background: linear-gradient(135deg, rgba(102, 126, 234, 0.95) 0%, rgba(118, 75, 162, 0.95) 100%); padding: 20px; border-radius: 15px; border: 2px solid #a78bfa; box-shadow: 0 10px 40px rgba(102, 126, 234, 0.4); min-width: 320px; backdrop-filter: blur(10px);">
                    
                    <!-- Header -->
                    <div style="display: flex; align-items: center; gap: 15px; margin-bottom: 15px;">
                        <div id="supernovaStatusIndicator" style="width: 12px; height: 12px; background: #ff6b6b; border-radius: 50%; box-shadow: 0 0 10px rgba(255, 107, 107, 0.5);"></div>
                        <div style="flex: 1;">
                            <div style="color: white; font-weight: 700; font-size: 16px;">Aevov × Supernova</div>
                            <div id="supernovaStatusText" style="color: rgba(255,255,255,0.8); font-size: 12px;">Say "Hey Supernova"</div>
                        </div>
                        <button id="voiceMicBtn" onclick="window.AevovSupernova.toggleListening()" 
                                style="width: 40px; height: 40px; background: rgba(255, 255, 255, 0.2); border: 2px solid rgba(255, 255, 255, 0.5); color: white; border-radius: 50%; font-size: 18px; cursor: pointer; transition: all 0.3s;">
                            🎤
                        </button>
                    </div>

                    <!-- Voice Visualizer -->
                    <div id="voiceWaveform" style="display: none; height: 40px; background: rgba(0, 0, 0, 0.3); border-radius: 8px; margin-bottom: 15px; padding: 8px; display: flex; align-items: center; justify-content: center; gap: 3px;">
                        ${Array.from({length: 15}, () => 
                            `<div class="wave-bar" style="width: 3px; background: #00ff88; border-radius: 2px; height: 8px; transition: height 0.1s;"></div>`
                        ).join('')}
                    </div>

                    <!-- Text Input (Collapsible) -->
                    <div style="background: rgba(0, 0, 0, 0.3); padding: 15px; border-radius: 10px;">
                        <div style="display: flex; gap: 8px; margin-bottom: 10px;">
                            <input type="text" id="aevovSupernovaInput" placeholder="Or type your question..." 
                                   style="flex: 1; padding: 10px; background: rgba(255, 255, 255, 0.1); border: 2px solid rgba(255, 255, 255, 0.3); border-radius: 6px; color: white; font-size: 13px;"
                                   onkeypress="if(event.key==='Enter') window.AevovSupernova.sendText()">
                            <button onclick="window.AevovSupernova.sendText()" 
                                    style="padding: 10px 18px; background: linear-gradient(135deg, #00ff88 0%, #00d4aa 100%); border: none; border-radius: 6px; color: #0a192f; font-weight: 700; cursor: pointer; font-size: 13px;">
                                Send
                            </button>
                        </div>
                        
                        <!-- Settings -->
                        <div style="display: flex; gap: 12px; font-size: 11px;">
                            <label style="display: flex; align-items: center; gap: 5px; color: rgba(255,255,255,0.8); cursor: pointer;">
                                <input type="checkbox" id="autoSpeakToggle" checked onchange="window.AevovSupernova.toggleAutoSpeak(this.checked)" style="cursor: pointer;">
                                Auto-speak
                            </label>
                            <label style="display: flex; align-items: center; gap: 5px; color: rgba(255,255,255,0.8); cursor: pointer;">
                                <input type="checkbox" id="showTextToggle" checked onchange="window.AevovSupernova.toggleShowText(this.checked)" style="cursor: pointer;">
                                Show text
                            </label>
                        </div>
                    </div>

                    <!-- Last Query Display -->
                    <div id="lastQueryDisplay" style="display: none; margin-top: 12px; padding: 12px; background: rgba(0, 0, 0, 0.3); border-radius: 8px; border-left: 3px solid #00ff88;">
                        <div style="color: rgba(255,255,255,0.6); font-size: 10px; margin-bottom: 4px;">LAST QUERY</div>
                        <div id="lastQueryText" style="color: white; font-size: 12px; line-height: 1.4;"></div>
                    </div>

                    <!-- Stats -->
                    <div style="margin-top: 12px; padding: 10px; background: rgba(0, 0, 0, 0.2); border-radius: 8px; font-size: 11px; color: rgba(255,255,255,0.7);">
                        <div>Mode: <span id="modeIndicator" style="color: #00ff88; font-weight: 600;">Voice + Text</span></div>
                        <div>Patterns: <span id="patternsCount" style="color: #a78bfa; font-weight: 600;">0</span></div>
                    </div>

                </div>

                <style>
                    @keyframes listening-pulse {
                        0%, 100% { background: #00ff88; box-shadow: 0 0 10px rgba(0, 255, 136, 0.5); }
                        50% { background: #00d4ff; box-shadow: 0 0 20px rgba(0, 212, 255, 0.8); }
                    }

                    #supernovaStatusIndicator.listening {
                        animation: listening-pulse 1.5s infinite;
                    }

                    #voiceMicBtn.active {
                        background: rgba(0, 255, 136, 0.3) !important;
                        border-color: #00ff88 !important;
                        box-shadow: 0 0 15px rgba(0, 255, 136, 0.5);
                    }
                </style>
            `;

            document.body.insertAdjacentHTML('beforeend', overlayHTML);
            this.updatePatternCount();
            console.log('✅ Overlay UI created');
        },

        /**
         * INIT SPEECH RECOGNITION
         */
        initSpeechRecognition() {
            if (this.config.useAnnyang && this.state.annyangAvailable) {
                console.log('🎤 Using annyang for speech recognition');

                annyang.setLanguage(this.config.language);

                // Add commands
                annyang.addCommands({
                    'hey supernova *query': (query) => {
                        this.state.conversationActive = true;
                        this.handleVoiceInput(query);
                    },
                    '*query': (query) => {
                        if (this.state.conversationActive) {
                            this.handleVoiceInput(query);
                        }
                    }
                });

                // Callbacks
                annyang.addCallback('start', () => {
                    this.state.listening = true;
                    this.updateStatus('Listening...', true);
                    this.showWaveform(true);
                });

                annyang.addCallback('end', () => {
                    this.state.listening = false;
                    this.updateStatus('Say "Hey Supernova"', false);
                    this.showWaveform(false);
                });

                annyang.addCallback('result', (phrases) => {
                    console.log('🎤 Heard:', phrases[0]);
                });

                // Start
                annyang.start({ autoRestart: true, continuous: true });

            } else if (this.config.useSpeechRecognition) {
                console.log('🎤 Using native SpeechRecognition');

                const SpeechRecognition = window.SpeechRecognition || window.webkitSpeechRecognition;
                this.state.recognition = new SpeechRecognition();
                
                this.state.recognition.continuous = true;
                this.state.recognition.interimResults = false;
                this.state.recognition.lang = this.config.language;

                this.state.recognition.onstart = () => {
                    this.state.listening = true;
                    this.updateStatus('Listening...', true);
                    this.showWaveform(true);
                };

                this.state.recognition.onend = () => {
                    this.state.listening = false;
                    this.updateStatus('Click mic to speak', false);
                    this.showWaveform(false);
                    
                    if (this.config.voiceEnabled) {
                        setTimeout(() => this.state.recognition.start(), 1000);
                    }
                };

                this.state.recognition.onresult = (event) => {
                    const last = event.results.length - 1;
                    const transcript = event.results[last][0].transcript.toLowerCase().trim();
                    
                    console.log('🎤 Heard:', transcript);

                    if (transcript.includes(this.config.wakeWord)) {
                        this.state.conversationActive = true;
                        const query = transcript.replace(this.config.wakeWord, '').trim();
                        if (query) {
                            this.handleVoiceInput(query);
                        } else {
                            this.speak('Yes? How can I help you?');
                        }
                    } else if (this.state.conversationActive) {
                        this.handleVoiceInput(transcript);
                    }
                };

                this.state.recognition.start();
            }
        },

        /**
         * HANDLE VOICE INPUT
         */
        async handleVoiceInput(transcript) {
            console.log('🎤 Processing:', transcript);

            this.state.lastQueryTime = Date.now();
            this.showLastQuery(transcript);

            try {
                // Process with Aevov NLU
                const response = await this.processQuery(transcript);

                // Make Supernova speak the response using the character's built-in system
                this.speak(response);

            } catch (error) {
                console.error('Processing error:', error);
                this.speak('Sorry, I encountered an error processing your request.');
            }
        },

        /**
         * SEND TEXT
         */
        async sendText() {
            const input = document.getElementById('aevovSupernovaInput');
            const text = input.value.trim();

            if (!text) return;

            input.value = '';
            this.showLastQuery(text);

            try {
                const response = await this.processQuery(text);
                this.speak(response);
            } catch (error) {
                console.error('Processing error:', error);
                this.speak('Sorry, I encountered an error.');
            }
        },

        /**
         * PROCESS QUERY through Aevov
         */
        async processQuery(query) {
            // Use Aevov NLU if available
            if (window.AevovNLU && window.AevovNLU.processWithNLU) {
                return await window.AevovNLU.processWithNLU(query, null);
            }
            
            // Use UnifiedChatSystem
            if (window.UnifiedChatSystem && window.UnifiedChatSystem.processPipeline) {
                return await window.UnifiedChatSystem.processPipeline(query);
            }

            // Pattern matching fallback
            if (window.matchPatterns) {
                const result = window.matchPatterns(query, 3);
                if (result.success && result.topMatch) {
                    return `I found information about ${result.topMatch.pattern.categoryName}. Confidence: ${(result.topMatch.confidence * 100).toFixed(0)}%`;
                }
            }

            // Conversational fallback
            return this.conversationalFallback(query);
        },

        /**
         * CONVERSATIONAL FALLBACK
         */
        conversationalFallback(query) {
            const lower = query.toLowerCase();

            if (/^(hi|hello|hey)/.test(lower)) {
                return "Hello! I'm Supernova, powered by Aevov. How can I help you today?";
            }

            if (/how are you/.test(lower)) {
                return "I'm doing wonderfully! My neural patterns are all synchronized. How can I assist you?";
            }

            if (/what can you/.test(lower)) {
                return "I can help you with coding questions, development tasks, design concepts, and general information. Just ask me anything!";
            }

            if (/thank/.test(lower)) {
                return "You're very welcome! I'm always happy to help.";
            }

            if (/bye|goodbye/.test(lower)) {
                return "Goodbye! Say 'Hey Supernova' anytime you need me again.";
            }

            return `I heard your query about "${query}". To give you a better answer, please generate more patterns using Ctrl+Shift+P, or try asking about coding, development, or technology topics!`;
        },

        /**
         * SPEAK using Supernova's built-in speech system
         */
        speak(text) {
            if (!this.config.autoSpeak) return;

            // Use Supernova's built-in speech system if available
            if (this.state.supernovaReady && window.SupernovaSpeech) {
                // Clean text (remove markdown)
                const cleanText = text.replace(/[*_#`]/g, '').replace(/\n\n/g, '. ');
                
                // Update speech indicator if it exists
                const speechIndicator = document.getElementById('speech-indicator');
                if (speechIndicator) {
                    speechIndicator.textContent = cleanText;
                    speechIndicator.style.display = 'block';
                }

                // Use Supernova's speech system (which triggers mouth animation)
                window.SupernovaSpeech.start(cleanText, 5);

            } else if ('speechSynthesis' in window) {
                // Fallback to basic speech synthesis
                const utterance = new SpeechSynthesisUtterance(text);
                utterance.rate = 0.9;
                utterance.pitch = 1.0;
                window.speechSynthesis.speak(utterance);
            }
        },

        /**
         * UPDATE STATUS
         */
        updateStatus(text, listening) {
            const statusText = document.getElementById('supernovaStatusText');
            const statusIndicator = document.getElementById('supernovaStatusIndicator');
            const micBtn = document.getElementById('voiceMicBtn');

            if (statusText) statusText.textContent = text;
            
            if (listening) {
                statusIndicator?.classList.add('listening');
                micBtn?.classList.add('active');
            } else {
                statusIndicator?.classList.remove('listening');
                micBtn?.classList.remove('active');
            }
        },

        /**
         * SHOW WAVEFORM
         */
        showWaveform(show) {
            const waveform = document.getElementById('voiceWaveform');
            if (!waveform) return;

            if (show) {
                waveform.style.display = 'flex';
                this.animateWaveform();
            } else {
                waveform.style.display = 'none';
            }
        },

        animateWaveform() {
            if (!this.state.listening) return;

            const bars = document.querySelectorAll('.wave-bar');
            bars.forEach(bar => {
                const height = Math.random() * 20 + 5;
                bar.style.height = height + 'px';
            });

            setTimeout(() => this.animateWaveform(), 100);
        },

        /**
         * SHOW LAST QUERY
         */
        showLastQuery(text) {
            const display = document.getElementById('lastQueryDisplay');
            const textEl = document.getElementById('lastQueryText');
            
            if (display && textEl && document.getElementById('showTextToggle').checked) {
                textEl.textContent = text;
                display.style.display = 'block';
            }
        },

        /**
         * TOGGLE LISTENING
         */
        toggleListening() {
            if (this.config.voiceEnabled) {
                this.config.voiceEnabled = false;
                this.updateStatus('Voice disabled', false);
                
                if (this.state.recognition) {
                    this.state.recognition.stop();
                } else if (this.config.useAnnyang) {
                    annyang.abort();
                }
            } else {
                this.config.voiceEnabled = true;
                this.updateStatus('Say "Hey Supernova"', false);
                
                if (this.state.recognition) {
                    this.state.recognition.start();
                } else if (this.config.useAnnyang) {
                    annyang.start();
                }
            }

            this.updateModeIndicator();
        },

        /**
         * TOGGLE AUTO-SPEAK
         */
        toggleAutoSpeak(enabled) {
            this.config.autoSpeak = enabled;
            console.log(`📢 Auto-speak: ${enabled ? 'ON' : 'OFF'}`);
        },

        /**
         * TOGGLE SHOW TEXT
         */
        toggleShowText(enabled) {
            const display = document.getElementById('lastQueryDisplay');
            if (display && !enabled) {
                display.style.display = 'none';
            }
        },

        /**
         * UPDATE MODE INDICATOR
         */
        updateModeIndicator() {
            const indicator = document.getElementById('modeIndicator');
            if (!indicator) return;

            if (this.config.voiceEnabled) {
                indicator.textContent = 'Voice + Text';
                indicator.style.color = '#00ff88';
            } else {
                indicator.textContent = 'Text Only';
                indicator.style.color = '#ff9f0a';
            }
        },

        /**
         * UPDATE PATTERN COUNT
         */
        updatePatternCount() {
            const countEl = document.getElementById('patternsCount');
            if (!countEl) return;

            let total = 0;
            if (window.advancedPatterns) {
                for (const cat in window.advancedPatterns) {
                    if (Array.isArray(window.advancedPatterns[cat])) {
                        total += window.advancedPatterns[cat].length;
                    }
                }
            }

            countEl.textContent = total;

            // Auto-update every 5 seconds
            setTimeout(() => this.updatePatternCount(), 5000);
        },

        /**
         * CONVERSATION TIMEOUT
         */
        setupConversationTimeout() {
            setInterval(() => {
                if (this.state.conversationActive && this.state.lastQueryTime) {
                    const elapsed = Date.now() - this.state.lastQueryTime;
                    if (elapsed > this.config.conversationTimeout) {
                        this.state.conversationActive = false;
                        console.log('💤 Conversation timed out');
                    }
                }
            }, 10000);
        }
    };

    // Export globally
    window.AevovSupernova = AevovSupernova;

    // Auto-initialize
    if (document.readyState === 'loading') {
        document.addEventListener('DOMContentLoaded', () => {
            setTimeout(() => AevovSupernova.init(), 2000);
        });
    } else {
        setTimeout(() => AevovSupernova.init(), 2000);
    }

    console.log('✅ Aevov-Supernova Integration loaded');
    console.log('🌟 Waiting for Supernova character...');

})();
