/**
 * ENHANCED CHAT UI FOR UNIFIED SYSTEM
 * Floating chat widget that works with unified_chat.js
 * Keyboard: Ctrl+Shift+C
 */

(function() {
    'use strict';

    console.log('🤖 Loading Enhanced Chat UI for Unified System...');

    const EnhancedChatUI = {
        /**
         * Initialize the enhanced chat UI
         */
        init() {
            console.log('⚡ Initializing Enhanced Chat UI...');
            
            this.waitForUnifiedSystem().then(() => {
                this.setupFloatingChat();
                this.setupKeyboardShortcut();
                console.log('✅ Enhanced Chat UI ready');
            });
        },

        /**
         * Wait for Unified Chat System
         */
        async waitForUnifiedSystem() {
            let attempts = 0;
            while (!window.UnifiedChatSystem && attempts < 50) {
                await new Promise(resolve => setTimeout(resolve, 200));
                attempts++;
            }
            
            if (!window.UnifiedChatSystem) {
                console.warn('⚠️ UnifiedChatSystem not found, UI will have limited functionality');
            } else {
                console.log('✅ UnifiedChatSystem detected');
            }
        },

        /**
         * Setup floating chat widget
         */
        setupFloatingChat() {
            const existingWidget = document.getElementById('unifiedChatWidget');
            if (existingWidget) {
                existingWidget.remove();
            }

            const chatWidget = document.createElement('div');
            chatWidget.id = 'unifiedChatWidget';
            chatWidget.style.cssText = `
                position: fixed;
                bottom: 30px;
                right: 30px;
                width: 420px;
                height: 650px;
                background: linear-gradient(135deg, #1a1a2e 0%, #16213e 100%);
                border-radius: 20px;
                box-shadow: 0 20px 60px rgba(0, 0, 0, 0.5);
                display: none;
                flex-direction: column;
                z-index: 9999;
                border: 1px solid rgba(0, 212, 255, 0.3);
            `;

            chatWidget.innerHTML = `
                <div style="padding: 20px; background: linear-gradient(135deg, #00d4ff, #0099cc); border-radius: 20px 20px 0 0; color: white; display: flex; justify-content: space-between; align-items: center;">
                    <div>
                        <div style="font-weight: 600; font-size: 18px;">💬 Aevov Unified Chat</div>
                        <div style="opacity: 0.9; font-size: 12px;" id="unifiedChatPatternCount">Initializing...</div>
                    </div>
                    <button onclick="EnhancedChatUI.toggleChat()" style="background: rgba(255,255,255,0.2); border: none; color: white; width: 32px; height: 32px; border-radius: 50%; cursor: pointer; font-size: 18px;">✕</button>
                </div>

                <div id="unifiedChatMessages" style="flex: 1; overflow-y: auto; padding: 20px; display: flex; flex-direction: column; gap: 15px;">
                    <div style="background: rgba(0, 212, 255, 0.1); padding: 15px; border-radius: 12px; border-left: 3px solid #00d4ff;">
                        <div style="font-weight: 600; margin-bottom: 8px;">👋 Welcome to Unified Chat!</div>
                        <div style="opacity: 0.9; font-size: 14px; line-height: 1.5;">
                            I'm powered by the Unified Chat System with advanced pattern matching, BIDC compression, and conversational AI. Ask me anything!
                        </div>
                    </div>
                </div>

                <div style="padding: 20px; border-top: 1px solid rgba(255,255,255,0.1);">
                    <div style="display: flex; gap: 10px;">
                        <input 
                            type="text" 
                            id="unifiedChatInput" 
                            placeholder="Ask me anything..." 
                            style="flex: 1; padding: 12px; background: rgba(0,0,0,0.3); border: 1px solid rgba(0,212,255,0.3); border-radius: 8px; color: white; outline: none;"
                            onkeypress="if(event.key === 'Enter') EnhancedChatUI.sendMessage()"
                        />
                        <button 
                            onclick="EnhancedChatUI.sendMessage()" 
                            style="background: linear-gradient(135deg, #00d4ff, #0099cc); border: none; color: white; padding: 12px 20px; border-radius: 8px; cursor: pointer; font-weight: 600;">
                            Send
                        </button>
                    </div>
                    <div style="margin-top: 10px; display: flex; justify-content: space-between; align-items: center;">
                        <div style="opacity: 0.6; font-size: 11px;">
                            Press Ctrl+Shift+C to toggle
                        </div>
                        <button 
                            onclick="EnhancedChatUI.clearChat()" 
                            style="background: rgba(255,255,255,0.1); border: none; color: rgba(255,255,255,0.6); padding: 4px 12px; border-radius: 4px; cursor: pointer; font-size: 11px;">
                            Clear Chat
                        </button>
                    </div>
                </div>
            `;

            document.body.appendChild(chatWidget);

            const floatingButton = document.createElement('button');
            floatingButton.id = 'unifiedChatToggle';
            floatingButton.style.cssText = `
                position: fixed;
                bottom: 30px;
                right: 30px;
                width: 60px;
                height: 60px;
                background: linear-gradient(135deg, #00d4ff, #0099cc);
                border: none;
                border-radius: 50%;
                color: white;
                font-size: 28px;
                cursor: pointer;
                box-shadow: 0 8px 24px rgba(0, 212, 255, 0.4);
                z-index: 9998;
                transition: transform 0.3s ease;
            `;
            floatingButton.innerHTML = '💬';
            floatingButton.onclick = () => this.toggleChat();

            document.body.appendChild(floatingButton);

            this.updatePatternCount();
        },

        /**
         * Toggle chat widget
         */
        toggleChat() {
            const widget = document.getElementById('unifiedChatWidget');
            const button = document.getElementById('unifiedChatToggle');
            
            if (widget.style.display === 'none' || widget.style.display === '') {
                widget.style.display = 'flex';
                button.style.display = 'none';
                this.updatePatternCount();
                document.getElementById('unifiedChatInput')?.focus();
            } else {
                widget.style.display = 'none';
                button.style.display = 'block';
            }
        },

        /**
         * Update pattern count display
         */
        updatePatternCount() {
            const countEl = document.getElementById('unifiedChatPatternCount');
            if (!countEl) return;

            const patterns = window.LOADED_CHAT_PATTERNS || [];
            if (patterns.length > 0) {
                countEl.textContent = `${patterns.length} patterns • Unified System`;
            } else {
                const allPatterns = this.getAllPatterns();
                if (allPatterns.length > 0) {
                    countEl.textContent = `${allPatterns.length} patterns available`;
                } else {
                    countEl.textContent = 'No patterns loaded';
                }
            }

            if (window.UnifiedChatSystem) {
                const status = window.UnifiedChatSystem.getStatus();
                if (status.initialized) {
                    countEl.textContent += ' • Ready';
                }
            }
        },

        /**
         * Send message
         */
        async sendMessage() {
            const input = document.getElementById('unifiedChatInput');
            const query = input?.value.trim();
            
            if (!query) return;

            this.addMessage('user', query);
            input.value = '';

            const thinkingMsg = this.addMessage('assistant', '🤔 Processing with Unified System...');

            try {
                let response;
                
                if (window.UnifiedChatSystem && window.ChatWidget && window.ChatWidget.processQuery) {
                    response = await window.ChatWidget.processQuery(query);
                } else if (window.ChatWidget && window.ChatWidget.processQuery) {
                    response = await window.ChatWidget.processQuery(query);
                } else {
                    response = this.fallbackResponse(query);
                }

                const messagesContainer = document.getElementById('unifiedChatMessages');
                if (messagesContainer && thinkingMsg) {
                    messagesContainer.removeChild(thinkingMsg);
                }

                this.addMessage('assistant', response);

            } catch (error) {
                console.error('Error sending message:', error);
                const messagesContainer = document.getElementById('unifiedChatMessages');
                if (messagesContainer && thinkingMsg) {
                    messagesContainer.removeChild(thinkingMsg);
                }
                this.addMessage('assistant', `❌ Error: ${error.message}`);
            }
        },

        /**
         * Add message to chat
         */
        addMessage(role, content) {
            const messagesContainer = document.getElementById('unifiedChatMessages');
            if (!messagesContainer) return null;

            const messageDiv = document.createElement('div');
            
            if (role === 'user') {
                messageDiv.style.cssText = `
                    background: linear-gradient(135deg, #00d4ff, #0099cc);
                    padding: 12px 16px;
                    border-radius: 12px;
                    color: white;
                    max-width: 80%;
                    align-self: flex-end;
                    margin-left: auto;
                    word-wrap: break-word;
                `;
            } else {
                messageDiv.style.cssText = `
                    background: rgba(255, 255, 255, 0.05);
                    padding: 12px 16px;
                    border-radius: 12px;
                    border-left: 3px solid #00d4ff;
                    max-width: 85%;
                    word-wrap: break-word;
                    line-height: 1.6;
                `;
            }

            const formattedContent = content
                .replace(/\*\*(.*?)\*\*/g, '<strong>$1</strong>')
                .replace(/\n/g, '<br>')
                .replace(/```\n?([\s\S]*?)\n?```/g, '<pre style="background: #1e1e1e; padding: 12px; border-radius: 6px; overflow-x: auto; margin: 8px 0;"><code>$1</code></pre>')
                .replace(/`([^`]+)`/g, '<code style="background: rgba(0,212,255,0.2); padding: 2px 6px; border-radius: 4px;">$1</code>');

            messageDiv.innerHTML = formattedContent;
            messagesContainer.appendChild(messageDiv);
            messagesContainer.scrollTop = messagesContainer.scrollHeight;

            return messageDiv;
        },

        /**
         * Clear chat
         */
        clearChat() {
            const messagesContainer = document.getElementById('unifiedChatMessages');
            if (!messagesContainer) return;

            messagesContainer.innerHTML = `
                <div style="background: rgba(0, 212, 255, 0.1); padding: 15px; border-radius: 12px; border-left: 3px solid #00d4ff;">
                    <div style="font-weight: 600; margin-bottom: 8px;">👋 Welcome to Unified Chat!</div>
                    <div style="opacity: 0.9; font-size: 14px; line-height: 1.5;">
                        I'm powered by the Unified Chat System with advanced pattern matching, BIDC compression, and conversational AI. Ask me anything!
                    </div>
                </div>
            `;

            if (window.UnifiedChatSystem && window.UnifiedChatSystem.clearHistory) {
                window.UnifiedChatSystem.clearHistory();
            }

            if (window.UnifiedChatSystem && window.UnifiedChatSystem.notify) {
                window.UnifiedChatSystem.notify('info', 'Chat Cleared', 'Conversation history has been reset');
            }
        },

        /**
         * Fallback response when unified system is unavailable
         */
        fallbackResponse(query) {
            const patterns = window.LOADED_CHAT_PATTERNS || this.getAllPatterns();
            
            if (patterns.length === 0) {
                return "⚠️ No patterns available. Please extract patterns from the Advanced Extractor tab and load them for chat.";
            }

            return `I received your query: "${query}"\n\nNote: The Unified Chat System is not fully initialized. Please ensure unified_chat.js is loaded correctly.`;
        },

        /**
         * Get all patterns
         */
        getAllPatterns() {
            const allPatterns = [];

            if (window.patterns) {
                Object.values(window.patterns).forEach(categoryPatterns => {
                    if (Array.isArray(categoryPatterns)) {
                        allPatterns.push(...categoryPatterns);
                    }
                });
            }

            if (window.advancedPatterns) {
                Object.values(window.advancedPatterns).forEach(categoryPatterns => {
                    if (Array.isArray(categoryPatterns)) {
                        allPatterns.push(...categoryPatterns);
                    }
                });
            }

            return allPatterns;
        },

        /**
         * Setup keyboard shortcut - Ctrl+Shift+C
         */
        setupKeyboardShortcut() {
            document.addEventListener('keydown', (e) => {
                if (e.ctrlKey && e.shiftKey && e.key === 'C') {
                    e.preventDefault();
                    this.toggleChat();
                }
            });

            console.log('✅ Keyboard shortcut setup (Ctrl+Shift+C)');
        }
    };

    window.EnhancedChatUI = EnhancedChatUI;

    if (document.readyState === 'loading') {
        document.addEventListener('DOMContentLoaded', () => {
            setTimeout(() => EnhancedChatUI.init(), 2000);
        });
    } else {
        setTimeout(() => EnhancedChatUI.init(), 2000);
    }

    const style = document.createElement('style');
    style.textContent = `
        #unifiedChatMessages::-webkit-scrollbar {
            width: 6px;
        }
        #unifiedChatMessages::-webkit-scrollbar-track {
            background: rgba(0,0,0,0.2);
            border-radius: 3px;
        }
        #unifiedChatMessages::-webkit-scrollbar-thumb {
            background: rgba(0,212,255,0.5);
            border-radius: 3px;
        }
        #unifiedChatMessages::-webkit-scrollbar-thumb:hover {
            background: rgba(0,212,255,0.7);
        }
        #unifiedChatToggle:hover {
            transform: scale(1.1);
        }
    `;
    document.head.appendChild(style);

    console.log('✅ Enhanced Chat UI for Unified System loaded');

})();
