/**
 * AEVCOIN & AEVMODEL INTEGRATION
 * Direct integration between AevCoin rewards and AevModel system
 * 
 * FEATURES:
 * - Model improvement rewards
 * - Internet layer participation rewards
 * - Neural Web contribution tracking
 * - WaterChain coordination
 * - Automatic reward distribution
 */

(function() {
    'use strict';

    console.log('💰 Loading AevCoin-AevModel Integration...');

    const AevCoinIntegration = {
        version: '1.0.0',

        state: {
            initialized: false,
            walletAddress: null,
            balance: 0,
            pendingRewards: [],
            contributionHistory: [],
            modelRewards: new Map()
        },

        config: {
            rewardRates: {
                modelImprovement: 10, // AEV per significant improvement
                patternContribution: 0.1, // AEV per pattern contributed
                networkParticipation: 0.01, // AEV per hour of participation
                inferenceExecution: 0.001, // AEV per inference
                dataSharing: 0.05 // AEV per MB shared
            },
            minimumWithdrawal: 1, // Minimum AEV to withdraw
            rewardDistributionInterval: 60000 // 1 minute
        },

        /**
         * INITIALIZE
         */
        async init() {
            if (this.state.initialized) {
                console.warn('⚠️ AevCoin Integration already initialized');
                return;
            }

            console.log('⚡ Initializing AevCoin Integration...');

            try {
                // Initialize wallet
                await this.initializeWallet();

                // Load balance
                await this.loadBalance();

                // Setup reward system
                this.setupRewardSystem();

                // Create integration UI
                this.createIntegrationUI();

                // Connect to WaterChain
                await this.connectWaterChain();

                // Setup automatic rewards
                this.setupAutomaticRewards();

                this.state.initialized = true;
                console.log('✅ AevCoin Integration Ready!');

            } catch (error) {
                console.error('❌ AevCoin Integration initialization failed:', error);
                throw error;
            }
        },

        /**
         * INITIALIZE WALLET
         */
        async initializeWallet() {
            // Get or create wallet address
            let address = localStorage.getItem('aevcoin_wallet_address');
            
            if (!address) {
                address = this.generateWalletAddress();
                localStorage.setItem('aevcoin_wallet_address', address);
                console.log('🆕 New wallet created:', address);
            } else {
                console.log('📱 Wallet loaded:', address);
            }

            this.state.walletAddress = address;
        },

        /**
         * GENERATE WALLET ADDRESS
         */
        generateWalletAddress() {
            const chars = '123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz';
            let address = 'AEV_';
            
            for (let i = 0; i < 40; i++) {
                address += chars.charAt(Math.floor(Math.random() * chars.length));
            }
            
            return address;
        },

        /**
         * LOAD BALANCE
         */
        async loadBalance() {
            try {
                const saved = localStorage.getItem('aevcoin_balance');
                if (saved) {
                    this.state.balance = parseFloat(saved);
                }
                
                console.log(`💰 Balance loaded: ${this.state.balance.toFixed(6)} AEV`);
            } catch (error) {
                console.warn('⚠️ Could not load balance:', error);
            }
        },

        /**
         * SAVE BALANCE
         */
        saveBalance() {
            try {
                localStorage.setItem('aevcoin_balance', this.state.balance.toString());
            } catch (error) {
                console.warn('⚠️ Could not save balance:', error);
            }
        },

        /**
         * SETUP REWARD SYSTEM
         */
        setupRewardSystem() {
            console.log('🎁 Setting up reward system...');

            // Hook into model improvement events
            window.addEventListener('ModelImproved', (event) => {
                this.rewardModelImprovement(event.detail);
            });

            // Hook into pattern contribution events
            window.addEventListener('PatternContributed', (event) => {
                this.rewardPatternContribution(event.detail);
            });

            // Hook into inference events
            window.addEventListener('InferenceExecuted', (event) => {
                this.rewardInferenceExecution(event.detail);
            });

            console.log('✅ Reward system setup complete');
        },

        /**
         * REWARD MODEL IMPROVEMENT
         */
        async rewardModelImprovement(details) {
            const reward = this.config.rewardRates.modelImprovement;
            
            await this.addReward({
                type: 'model_improvement',
                amount: reward,
                description: `Model improved: ${details.modelName}`,
                details,
                timestamp: Date.now()
            });

            console.log(`💰 Earned ${reward} AEV for model improvement`);

            // Track model-specific rewards
            const modelRewards = this.state.modelRewards.get(details.modelName) || 0;
            this.state.modelRewards.set(details.modelName, modelRewards + reward);
        },

        /**
         * REWARD PATTERN CONTRIBUTION
         */
        async rewardPatternContribution(details) {
            const reward = this.config.rewardRates.patternContribution * (details.patterns || 1);
            
            await this.addReward({
                type: 'pattern_contribution',
                amount: reward,
                description: `Contributed ${details.patterns} pattern(s)`,
                details,
                timestamp: Date.now()
            });

            console.log(`💰 Earned ${reward.toFixed(3)} AEV for pattern contribution`);
        },

        /**
         * REWARD INFERENCE EXECUTION
         */
        async rewardInferenceExecution(details) {
            const reward = this.config.rewardRates.inferenceExecution;
            
            await this.addReward({
                type: 'inference_execution',
                amount: reward,
                description: 'Inference executed',
                details,
                timestamp: Date.now()
            });
        },

        /**
         * REWARD NETWORK PARTICIPATION
         */
        async rewardNetworkParticipation(hours) {
            const reward = this.config.rewardRates.networkParticipation * hours;
            
            await this.addReward({
                type: 'network_participation',
                amount: reward,
                description: `${hours} hours of network participation`,
                timestamp: Date.now()
            });

            console.log(`💰 Earned ${reward.toFixed(3)} AEV for network participation`);
        },

        /**
         * ADD REWARD
         */
        async addReward(reward) {
            this.state.pendingRewards.push(reward);
            this.state.contributionHistory.push(reward);

            // Keep history size manageable
            if (this.state.contributionHistory.length > 1000) {
                this.state.contributionHistory.shift();
            }

            // Update UI
            this.updateIntegrationUI();
        },

        /**
         * PROCESS PENDING REWARDS
         */
        async processPendingRewards() {
            if (this.state.pendingRewards.length === 0) {
                return;
            }

            console.log(`💰 Processing ${this.state.pendingRewards.length} pending rewards...`);

            const totalReward = this.state.pendingRewards.reduce((sum, r) => sum + r.amount, 0);

            // Add to balance
            this.state.balance += totalReward;
            this.saveBalance();

            // Submit to WaterChain if connected
            if (window.MetaCoordinator && window.MetaCoordinator.state.waterchainConnected) {
                for (const reward of this.state.pendingRewards) {
                    await window.MetaCoordinator.queueReward(
                        this.state.walletAddress,
                        reward.type,
                        reward.amount,
                        reward.description
                    );
                }
            }

            // Clear pending rewards
            this.state.pendingRewards = [];

            // Update UI
            this.updateIntegrationUI();

            console.log(`✅ Processed rewards: +${totalReward.toFixed(6)} AEV`);
        },

        /**
         * SETUP AUTOMATIC REWARDS
         */
        setupAutomaticRewards() {
            // Process pending rewards periodically
            setInterval(() => {
                this.processPendingRewards();
            }, this.config.rewardDistributionInterval);

            // Track network participation time
            setInterval(() => {
                // Award for 1 hour of participation
                this.rewardNetworkParticipation(this.config.rewardDistributionInterval / 3600000);
            }, this.config.rewardDistributionInterval);

            console.log('✅ Automatic rewards enabled');
        },

        /**
         * CONNECT WATERCHAIN
         */
        async connectWaterChain() {
            if (!window.MetaCoordinator) {
                console.warn('⚠️ Meta Coordinator not available');
                return;
            }

            // Register wallet with WaterChain
            try {
                await window.MetaCoordinator.registerNode('individual', {
                    walletAddress: this.state.walletAddress,
                    type: 'aevmodel_contributor'
                });

                console.log('✅ Wallet registered with WaterChain');
            } catch (error) {
                console.warn('⚠️ WaterChain registration failed:', error);
            }
        },

        /**
         * CREATE INTEGRATION UI
         */
        createIntegrationUI() {
            const uiHTML = `
                <div id="aevcoinIntegrationPanel" style="position: fixed; left: 50%; transform: translateX(-50%); bottom: 20px; width: 500px; background: linear-gradient(135deg, #1a1a2e 0%, #2d2d44 100%); border: 2px solid #00ff88; border-radius: 15px; padding: 20px; z-index: 9997; box-shadow: 0 10px 50px rgba(0, 255, 136, 0.3);">
                    
                    <h3 style="margin: 0 0 15px 0; color: white; font-size: 18px; text-align: center;">💰 AevCoin Rewards</h3>

                    <div style="background: rgba(0, 255, 136, 0.1); border-left: 3px solid #00ff88; padding: 15px; border-radius: 8px; margin-bottom: 15px;">
                        <div style="text-align: center; margin-bottom: 10px;">
                            <div style="color: #00ff88; font-size: 32px; font-weight: 700;" id="aevcoin_balance">0.000000</div>
                            <div style="color: rgba(255,255,255,0.7); font-size: 13px;">AEV Balance</div>
                        </div>
                        <div style="background: rgba(0,0,0,0.3); padding: 8px; border-radius: 6px; font-family: monospace; font-size: 11px; color: rgba(255,255,255,0.6); text-align: center; overflow: hidden; text-overflow: ellipsis; white-space: nowrap;" id="aevcoin_address">
                            ${this.state.walletAddress}
                        </div>
                    </div>

                    <div style="display: grid; grid-template-columns: repeat(2, 1fr); gap: 10px; margin-bottom: 15px;">
                        <div style="background: rgba(0, 212, 255, 0.1); padding: 12px; border-radius: 8px; text-align: center;">
                            <div style="color: #00d4ff; font-size: 20px; font-weight: 600;" id="aevcoin_pending">0</div>
                            <div style="color: rgba(255,255,255,0.7); font-size: 11px;">Pending Rewards</div>
                        </div>
                        <div style="background: rgba(167, 139, 250, 0.1); padding: 12px; border-radius: 8px; text-align: center;">
                            <div style="color: #a78bfa; font-size: 20px; font-weight: 600;" id="aevcoin_contributions">0</div>
                            <div style="color: rgba(255,255,255,0.7); font-size: 11px;">Total Contributions</div>
                        </div>
                    </div>

                    <details style="margin-bottom: 15px;">
                        <summary style="color: #00ff88; font-weight: 600; cursor: pointer; margin-bottom: 10px; font-size: 14px;">📊 Earnings Breakdown</summary>
                        <div style="padding-left: 15px; max-height: 150px; overflow-y: auto;">
                            <div id="earningsBreakdown" style="display: flex; flex-direction: column; gap: 8px;">
                                <div style="color: rgba(255,255,255,0.6); font-size: 12px; font-style: italic;">No earnings yet</div>
                            </div>
                        </div>
                    </details>

                    <details>
                        <summary style="color: #00ff88; font-weight: 600; cursor: pointer; margin-bottom: 10px; font-size: 14px;">🎁 Reward Rates</summary>
                        <div style="padding-left: 15px; font-size: 12px; color: rgba(255,255,255,0.7);">
                            <div style="margin-bottom: 5px;">• Model Improvement: ${this.config.rewardRates.modelImprovement} AEV</div>
                            <div style="margin-bottom: 5px;">• Pattern Contribution: ${this.config.rewardRates.patternContribution} AEV</div>
                            <div style="margin-bottom: 5px;">• Network Participation: ${this.config.rewardRates.networkParticipation} AEV/hour</div>
                            <div style="margin-bottom: 5px;">• Inference Execution: ${this.config.rewardRates.inferenceExecution} AEV</div>
                            <div>• Data Sharing: ${this.config.rewardRates.dataSharing} AEV/MB</div>
                        </div>
                    </details>
                </div>
            `;

            document.body.insertAdjacentHTML('beforeend', uiHTML);

            // Update UI periodically
            setInterval(() => this.updateIntegrationUI(), 2000);

            console.log('✅ Integration UI created');
        },

        /**
         * UPDATE INTEGRATION UI
         */
        updateIntegrationUI() {
            const balanceEl = document.getElementById('aevcoin_balance');
            const pendingEl = document.getElementById('aevcoin_pending');
            const contributionsEl = document.getElementById('aevcoin_contributions');
            const addressEl = document.getElementById('aevcoin_address');

            if (balanceEl) balanceEl.textContent = this.state.balance.toFixed(6);
            if (pendingEl) pendingEl.textContent = this.state.pendingRewards.length;
            if (contributionsEl) contributionsEl.textContent = this.state.contributionHistory.length;
            if (addressEl) addressEl.textContent = this.state.walletAddress;

            // Update earnings breakdown
            this.updateEarningsBreakdown();
        },

        /**
         * UPDATE EARNINGS BREAKDOWN
         */
        updateEarningsBreakdown() {
            const container = document.getElementById('earningsBreakdown');
            if (!container) return;

            // Group by type
            const breakdown = {};
            this.state.contributionHistory.forEach(contrib => {
                if (!breakdown[contrib.type]) {
                    breakdown[contrib.type] = { count: 0, total: 0 };
                }
                breakdown[contrib.type].count++;
                breakdown[contrib.type].total += contrib.amount;
            });

            if (Object.keys(breakdown).length === 0) {
                container.innerHTML = '<div style="color: rgba(255,255,255,0.6); font-size: 12px; font-style: italic;">No earnings yet</div>';
                return;
            }

            container.innerHTML = Object.entries(breakdown)
                .sort((a, b) => b[1].total - a[1].total)
                .map(([type, data]) => `
                    <div style="background: rgba(0, 255, 136, 0.1); padding: 8px; border-radius: 6px;">
                        <div style="display: flex; justify-content: space-between; align-items: center;">
                            <span style="color: white; font-size: 12px; text-transform: capitalize;">${type.replace(/_/g, ' ')}</span>
                            <span style="color: #00ff88; font-weight: 600; font-size: 12px;">${data.total.toFixed(6)} AEV</span>
                        </div>
                        <div style="color: rgba(255,255,255,0.6); font-size: 10px;">${data.count} contribution(s)</div>
                    </div>
                `).join('');
        },

        /**
         * TRIGGER MODEL IMPROVEMENT REWARD (for testing)
         */
        triggerModelImprovement(modelName) {
            window.dispatchEvent(new CustomEvent('ModelImproved', {
                detail: { modelName, improvement: 0.05 }
            }));
        },

        /**
         * TRIGGER PATTERN CONTRIBUTION REWARD (for testing)
         */
        triggerPatternContribution(patterns) {
            window.dispatchEvent(new CustomEvent('PatternContributed', {
                detail: { patterns }
            }));
        },

        /**
         * GET STATUS
         */
        getStatus() {
            return {
                initialized: this.state.initialized,
                walletAddress: this.state.walletAddress,
                balance: this.state.balance,
                pendingRewards: this.state.pendingRewards.length,
                totalContributions: this.state.contributionHistory.length
            };
        }
    };

    // Auto-initialize
    if (document.readyState === 'loading') {
        document.addEventListener('DOMContentLoaded', () => {
            AevCoinIntegration.init();
        });
    } else {
        AevCoinIntegration.init();
    }

    // Export globally
    window.AevCoinIntegration = AevCoinIntegration;

    console.log('✅ AevCoin-AevModel Integration loaded');
    console.log('💰 Features: Model rewards, Network participation, Automatic distribution, WaterChain integration');

})();