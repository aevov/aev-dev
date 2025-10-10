/**
 * UNIFIED DRAG-DROP SYSTEM
 * Centralized drag-drop management for all Aevov components
 * 
 * FIXES:
 * - Prevents multiple initialization
 * - Mutation observer for dynamic elements
 * - Integrated with Master Orchestrator
 * - Touch support
 * - Z-index management
 * - Performance optimized
 */

(function() {
    'use strict';

    console.log('🖱️ Loading Unified Drag-Drop System...');

    const UnifiedDragDrop = {
        version: '2.0.0',

        state: {
            initialized: false,
            dragging: false,
            dragElement: null,
            ghost: null,
            offset: { x: 0, y: 0 },
            startPos: { x: 0, y: 0 },
            registeredElements: new Set(),
            mutationObserver: null
        },

        config: {
            ghostOpacity: 0.7,
            zIndexDragging: 99999,
            zIndexNormal: 9998,
            smoothing: true,
            touchEnabled: true
        },

        /**
         * INITIALIZE SYSTEM
         */
        init() {
            if (this.state.initialized) {
                console.warn('⚠️ Drag-Drop already initialized');
                return;
            }

            console.log('⚡ Initializing Unified Drag-Drop...');

            // Setup mutation observer for dynamic elements
            this.setupMutationObserver();

            // Apply to existing elements
            this.applyToExistingElements();

            // Integrate with Master Orchestrator
            this.setupIntegration();

            this.state.initialized = true;
            console.log('✅ Unified Drag-Drop Ready!');
        },

        /**
         * SETUP MUTATION OBSERVER - WATCHES FOR NEW ELEMENTS
         */
        setupMutationObserver() {
            this.state.mutationObserver = new MutationObserver((mutations) => {
                mutations.forEach((mutation) => {
                    mutation.addedNodes.forEach((node) => {
                        if (node.nodeType === 1) { // Element node
                            this.checkAndApplyDraggable(node);
                        }
                    });
                });
            });

            this.state.mutationObserver.observe(document.body, {
                childList: true,
                subtree: true
            });

            console.log('✅ Mutation observer setup for dynamic elements');
        },

        /**
         * CHECK AND APPLY DRAGGABLE TO ELEMENT
         */
        checkAndApplyDraggable(element) {
            // List of draggable selectors
            const draggableSelectors = [
                '#aevovSupernovaOverlay',
                '#nlpPopup',
                '#ml5NeuralPanel',
                '#aevmerStreamerInterface',
                '#multiStorageInterface',
                '#patternGeneratorModal',
                '#nlpCompromisePanel',
                '#aevovSystemDock',
                '.draggable-popup',
                '.draggable-panel'
            ];

            draggableSelectors.forEach(selector => {
                if (element.matches && element.matches(selector)) {
                    this.makeDraggable(element, {
                        onDragStart: () => console.log(`🖱️ Dragging: ${selector}`),
                        onDragEnd: (el, dx, dy) => console.log(`✅ Moved ${selector} by ${dx}px, ${dy}px`)
                    });
                } else if (element.querySelector) {
                    const child = element.querySelector(selector);
                    if (child && !this.state.registeredElements.has(child)) {
                        this.makeDraggable(child, {
                            onDragStart: () => console.log(`🖱️ Dragging: ${selector}`),
                            onDragEnd: (el, dx, dy) => console.log(`✅ Moved ${selector} by ${dx}px, ${dy}px`)
                        });
                    }
                }
            });
        },

        /**
         * APPLY TO EXISTING ELEMENTS
         */
        applyToExistingElements() {
            console.log('🔍 Scanning for existing draggable elements...');

            const selectors = [
                { id: 'aevovSupernovaOverlay', name: 'Supernova Overlay' },
                { id: 'nlpPopup', name: 'NLP Popup', handle: 'nlpPopupHeader' },
                { id: 'ml5NeuralPanel', name: 'ML5 Neural Panel' },
                { id: 'aevmerStreamerInterface', name: 'Aevmer Streamer' },
                { id: 'multiStorageInterface', name: 'Multi-Storage', handle: 'multiStorageHeader' },
                { id: 'patternGeneratorModal', name: 'Pattern Generator' },
                { id: 'nlpCompromisePanel', name: 'NLP Compromise Panel' }
            ];

            selectors.forEach(({ id, name, handle }) => {
                const element = document.getElementById(id);
                if (element) {
                    const handleEl = handle ? document.getElementById(handle) : null;
                    this.makeDraggable(element, {
                        handle: handleEl,
                        onDragStart: () => console.log(`🖱️ Dragging: ${name}`),
                        onDragEnd: (el, dx, dy) => console.log(`✅ Moved ${name} by ${dx}px, ${dy}px`)
                    });
                    console.log(`  ✓ Applied to: ${name}`);
                }
            });

            console.log('✅ Existing elements processed');
        },

        /**
         * MAKE ELEMENT DRAGGABLE
         */
        makeDraggable(element, options = {}) {
            if (!element || this.state.registeredElements.has(element)) {
                return;
            }

            const handle = options.handle || element;

            if (!handle) {
                console.warn('⚠️ No handle found for draggable element');
                return;
            }

            // Mark as registered
            this.state.registeredElements.add(element);

            // Add draggable cursor
            handle.style.cursor = 'move';

            // Store original position
            const originalPosition = element.style.position;
            if (!originalPosition || originalPosition === 'static') {
                element.style.position = 'fixed';
            }

            // Mouse/Touch event handlers
            const startHandler = (event) => {
                // Prevent if already dragging
                if (this.state.dragging) return;

                // Get coordinates
                const clientX = event.clientX || (event.touches && event.touches[0].clientX);
                const clientY = event.clientY || (event.touches && event.touches[0].clientY);

                this.state.dragging = true;
                this.state.dragElement = element;

                // Store starting position
                const rect = element.getBoundingClientRect();
                this.state.offset.x = clientX - rect.left;
                this.state.offset.y = clientY - rect.top;
                this.state.startPos.x = rect.left;
                this.state.startPos.y = rect.top;

                // Z-index management
                element.style.zIndex = this.config.zIndexDragging;

                // Create ghost if configured
                if (this.config.ghostOpacity < 1) {
                    this.state.ghost = element.cloneNode(true);
                    this.state.ghost.style.position = 'fixed';
                    this.state.ghost.style.opacity = this.config.ghostOpacity;
                    this.state.ghost.style.pointerEvents = 'none';
                    this.state.ghost.style.zIndex = this.config.zIndexDragging - 1;
                    document.body.appendChild(this.state.ghost);
                }

                // Callback
                if (options.onDragStart) {
                    options.onDragStart(element, event);
                }

                // Add move and end listeners
                document.addEventListener('mousemove', moveHandler);
                document.addEventListener('mouseup', endHandler);
                
                if (this.config.touchEnabled) {
                    document.addEventListener('touchmove', moveHandler, { passive: false });
                    document.addEventListener('touchend', endHandler);
                }

                event.preventDefault();
            };

            const moveHandler = (event) => {
                if (!this.state.dragging || this.state.dragElement !== element) return;

                const clientX = event.clientX || (event.touches && event.touches[0].clientX);
                const clientY = event.clientY || (event.touches && event.touches[0].clientY);

                const newX = clientX - this.state.offset.x;
                const newY = clientY - this.state.offset.y;

                // Update position
                element.style.left = newX + 'px';
                element.style.top = newY + 'px';

                // Update ghost
                if (this.state.ghost) {
                    this.state.ghost.style.left = newX + 'px';
                    this.state.ghost.style.top = newY + 'px';
                }

                // Callback
                if (options.onDragMove) {
                    options.onDragMove(element, newX, newY, event);
                }

                event.preventDefault();
            };

            const endHandler = (event) => {
                if (!this.state.dragging || this.state.dragElement !== element) return;

                const deltaX = parseFloat(element.style.left) - this.state.startPos.x;
                const deltaY = parseFloat(element.style.top) - this.state.startPos.y;

                // Reset z-index
                element.style.zIndex = this.config.zIndexNormal;

                // Remove ghost
                if (this.state.ghost && this.state.ghost.parentNode) {
                    this.state.ghost.parentNode.removeChild(this.state.ghost);
                    this.state.ghost = null;
                }

                // Callback
                if (options.onDragEnd) {
                    options.onDragEnd(element, deltaX, deltaY, event);
                }

                // Cleanup
                document.removeEventListener('mousemove', moveHandler);
                document.removeEventListener('mouseup', endHandler);
                
                if (this.config.touchEnabled) {
                    document.removeEventListener('touchmove', moveHandler);
                    document.removeEventListener('touchend', endHandler);
                }

                this.state.dragging = false;
                this.state.dragElement = null;
            };

            // Attach start handler
            handle.addEventListener('mousedown', startHandler);
            
            if (this.config.touchEnabled) {
                handle.addEventListener('touchstart', startHandler, { passive: false });
            }

            console.log(`✅ Made element draggable`);
        },

        /**
         * SETUP INTEGRATION WITH MASTER ORCHESTRATOR
         */
        setupIntegration() {
            if (window.MasterOrchestrator) {
                window.MasterOrchestrator.registerComponent('DragDrop', this);
                console.log('✅ Integrated with Master Orchestrator');
            }

            // Listen for Master Orchestrator ready event
            window.addEventListener('MasterOrchestratorReady', () => {
                if (window.MasterOrchestrator) {
                    window.MasterOrchestrator.registerComponent('DragDrop', this);
                    console.log('✅ Integrated with Master Orchestrator (late)');
                }
            });
        },

        /**
         * REMOVE DRAGGABLE
         */
        removeDraggable(element) {
            if (!element || !this.state.registeredElements.has(element)) {
                return;
            }

            this.state.registeredElements.delete(element);
            // Note: Event listeners are cleaned up automatically when element is removed
            console.log('✅ Removed draggable from element');
        },

        /**
         * GET STATUS
         */
        getStatus() {
            return {
                initialized: this.state.initialized,
                dragging: this.state.dragging,
                registeredElements: this.state.registeredElements.size
            };
        },

        /**
         * DESTROY
         */
        destroy() {
            if (this.state.mutationObserver) {
                this.state.mutationObserver.disconnect();
            }

            this.state.registeredElements.clear();
            this.state.initialized = false;

            console.log('✅ Unified Drag-Drop destroyed');
        }
    };

    // Auto-initialize
    if (document.readyState === 'loading') {
        document.addEventListener('DOMContentLoaded', () => {
            UnifiedDragDrop.init();
        });
    } else {
        UnifiedDragDrop.init();
    }

    // Export globally
    window.UnifiedDragDrop = UnifiedDragDrop;

    console.log('✅ Unified Drag-Drop System loaded');
    console.log('🔧 Features: Mutation observer, touch support, z-index management');

})();