/**
 * ADAPTIVE REWARD MODEL WITH ANTI-WHALE MECHANICS
 * Dynamic reward system that prevents whale abuse
 * 
 * FEATURES:
 * - Min/max reward thresholds
 * - Network maturity factor
 * - Progressive dilution
 * - Whale detection and mitigation
 * - Fair distribution algorithms
 * - Contribution-based scaling
 * - Time-weighted rewards
 * - Reputation-based multipliers
 */

(function() {
    'use strict';

    console.log('📈 Loading Adaptive Reward Model...');

    const AdaptiveRewardModel = {
        version: '1.0.0',

        state: {
            initialized: false,
            networkAge: 0, // Days since launch
            totalParticipants: 0,
            totalContributions: 0,
            whaleAddresses: new Set(),
            rewardHistory: [],
            networkMaturity: 0 // 0-1 scale
        },

        config: {
            // Reward thresholds (min/max)
            rewardLimits: {
                modelImprovement: { min: 1, max: 50, base: 10 },
                patternContribution: { min: 0.01, max: 1, base: 0.1 },
                networkParticipation: { min: 0.001, max: 0.1, base: 0.01 },
                inferenceExecution: { min: 0.0001, max: 0.01, base: 0.001 },
                dataSharing: { min: 0.001, max: 0.5, base: 0.05 },
                meshcoreRouting: { min: 0.00001, max: 0.001, base: 0.0001 }
            },

            // Whale detection thresholds
            whaleThresholds: {
                balancePercentage: 5, // >5% of total supply
                dailyEarningsPercentage: 10, // >10% of daily rewards
                contributionRatio: 100 // Earnings >> contributions
            },

            // Network maturity stages
            maturityStages: {
                early: { days: 0, multiplier: 1.5, description: 'Early adopter bonus' },
                growth: { days: 90, multiplier: 1.2, description: 'Growth phase' },
                mature: { days: 365, multiplier: 1.0, description: 'Mature network' },
                established: { days: 730, multiplier: 0.8, description: 'Established network' }
            },

            // Anti-whale mechanics
            antiWhale: {
                enabled: true,
                maxDailyEarnings: 1000, // Max AEV per day per address
                progressiveTax: true, // Tax on large rewards
                taxRates: [
                    { threshold: 100, rate: 0 },
                    { threshold: 500, rate: 0.1 },
                    { threshold: 1000, rate: 0.2 },
                    { threshold: 5000, rate: 0.3 },
                    { threshold: Infinity, rate: 0.5 }
                ],
                redistributionPool: true
            }
        },

        /**
         * INITIALIZE
         */
        async init() {
            if (this.state.initialized) {
                console.warn('⚠️ Adaptive Reward Model already initialized');
                return;
            }

            console.log('⚡ Initializing Adaptive Reward Model...');

            try {
                // Load network state
                await this.loadNetworkState();

                // Calculate network maturity
                this.updateNetworkMaturity();

                // Setup monitoring
                this.setupMonitoring();

                // Create UI
                this.createAdaptiveRewardUI();

                // Integrate with AevCoin
                this.integrateWithAevCoin();

                this.state.initialized = true;
                console.log('✅ Adaptive Reward Model Ready!');

                // Notify
                window.dispatchEvent(new CustomEvent('AdaptiveRewardModelReady'));

            } catch (error) {
                console.error('❌ Adaptive Reward Model initialization failed:', error);
                throw error;
            }
        },

        /**
         * LOAD NETWORK STATE
         */
        async loadNetworkState() {
            try {
                const saved = localStorage.getItem('adaptive_reward_state');
                if (saved) {
                    const state = JSON.parse(saved);
                    this.state.networkAge = state.networkAge || 0;
                    this.state.totalParticipants = state.totalParticipants || 0;
                    this.state.totalContributions = state.totalContributions || 0;
                    console.log(`✅ Network state loaded: ${this.state.networkAge} days old`);
                } else {
                    // New network
                    this.state.networkAge = 0;
                    this.saveNetworkState();
                }
            } catch (error) {
                console.warn('⚠️ Could not load network state:', error);
            }
        },

        /**
         * SAVE NETWORK STATE
         */
        saveNetworkState() {
            try {
                const state = {
                    networkAge: this.state.networkAge,
                    totalParticipants: this.state.totalParticipants,
                    totalContributions: this.state.totalContributions,
                    lastUpdate: Date.now()
                };
                localStorage.setItem('adaptive_reward_state', JSON.stringify(state));
            } catch (error) {
                console.warn('⚠️ Could not save network state:', error);
            }
        },

        /**
         * UPDATE NETWORK MATURITY
         */
        updateNetworkMaturity() {
            const stages = this.config.maturityStages;
            
            if (this.state.networkAge < stages.growth.days) {
                this.state.networkMaturity = this.state.networkAge / stages.growth.days * 0.25;
            } else if (this.state.networkAge < stages.mature.days) {
                this.state.networkMaturity = 0.25 + ((this.state.networkAge - stages.growth.days) / (stages.mature.days - stages.growth.days)) * 0.25;
            } else if (this.state.networkAge < stages.established.days) {
                this.state.networkMaturity = 0.5 + ((this.state.networkAge - stages.mature.days) / (stages.established.days - stages.mature.days)) * 0.25;
            } else {
                this.state.networkMaturity = Math.min(1, 0.75 + (this.state.networkAge - stages.established.days) / 1000);
            }

            console.log(`📈 Network maturity: ${(this.state.networkMaturity * 100).toFixed(1)}%`);
        },

        /**
         * CALCULATE ADAPTIVE REWARD
         */
        calculateAdaptiveReward(rewardType, baseAmount, contributorAddress, context = {}) {
            console.log(`💰 Calculating adaptive reward for: ${rewardType}`);

            // Get reward limits
            const limits = this.config.rewardLimits[rewardType];
            if (!limits) {
                console.warn(`⚠️ Unknown reward type: ${rewardType}`);
                return baseAmount;
            }

            // Step 1: Network maturity adjustment
            const maturityMultiplier = this.getMaturityMultiplier();
            let reward = baseAmount * maturityMultiplier;

            // Step 2: Apply min/max bounds
            reward = Math.max(limits.min, Math.min(limits.max, reward));

            // Step 3: Check whale status
            const isWhale = this.isWhaleAddress(contributorAddress);
            
            if (isWhale && this.config.antiWhale.enabled) {
                console.log(`🐋 Whale detected: ${contributorAddress}`);
                reward = this.applyAntiWhaleMechanics(reward, contributorAddress);
            }

            // Step 4: Progressive tax
            if (this.config.antiWhale.progressiveTax) {
                reward = this.applyProgressiveTax(reward, contributorAddress);
            }

            // Step 5: Contribution-based scaling
            reward = this.applyContributionScaling(reward, contributorAddress, context);

            // Step 6: Time-weighted adjustment
            reward = this.applyTimeWeighting(reward, contributorAddress);

            // Step 7: Reputation multiplier
            reward = this.applyReputationMultiplier(reward, contributorAddress);

            // Record reward
            this.recordReward(contributorAddress, rewardType, reward, baseAmount);

            console.log(`✅ Final reward: ${reward.toFixed(6)} AEV (base: ${baseAmount}, multiplier: ${(reward/baseAmount).toFixed(2)}x)`);

            return reward;
        },

        /**
         * GET MATURITY MULTIPLIER
         */
        getMaturityMultiplier() {
            const stages = this.config.maturityStages;
            const age = this.state.networkAge;

            if (age < stages.growth.days) {
                return stages.early.multiplier;
            } else if (age < stages.mature.days) {
                return stages.growth.multiplier;
            } else if (age < stages.established.days) {
                return stages.mature.multiplier;
            } else {
                return stages.established.multiplier;
            }
        },

        /**
         * IS WHALE ADDRESS
         */
        isWhaleAddress(address) {
            // Check if address is already marked as whale
            if (this.state.whaleAddresses.has(address)) {
                return true;
            }

            // Check balance percentage (would need integration with actual balance system)
            const addressBalance = this.getAddressBalance(address);
            const totalSupply = 21000000; // 21M total AevCoin
            
            if ((addressBalance / totalSupply) * 100 > this.config.whaleThresholds.balancePercentage) {
                this.state.whaleAddresses.add(address);
                console.log(`🐋 New whale detected: ${address} (${((addressBalance / totalSupply) * 100).toFixed(2)}% of supply)`);
                return true;
            }

            // Check daily earnings
            const dailyEarnings = this.getDailyEarnings(address);
            const totalDailyRewards = this.getTotalDailyRewards();
            
            if (totalDailyRewards > 0 && (dailyEarnings / totalDailyRewards) * 100 > this.config.whaleThresholds.dailyEarningsPercentage) {
                this.state.whaleAddresses.add(address);
                console.log(`🐋 Whale detected by daily earnings: ${address}`);
                return true;
            }

            return false;
        },

        /**
         * APPLY ANTI-WHALE MECHANICS
         */
        applyAntiWhaleMechanics(reward, address) {
            const dailyEarnings = this.getDailyEarnings(address);
            const maxDaily = this.config.antiWhale.maxDailyEarnings;

            if (dailyEarnings + reward > maxDaily) {
                const cappedReward = Math.max(0, maxDaily - dailyEarnings);
                const excess = reward - cappedReward;

                if (this.config.antiWhale.redistributionPool && excess > 0) {
                    this.addToRedistributionPool(excess);
                }

                console.log(`🚫 Whale reward capped: ${reward.toFixed(6)} → ${cappedReward.toFixed(6)} AEV`);
                return cappedReward;
            }

            return reward;
        },

        /**
         * APPLY PROGRESSIVE TAX
         */
        applyProgressiveTax(reward, address) {
            const dailyEarnings = this.getDailyEarnings(address);
            const totalEarnings = dailyEarnings + reward;

            // Find applicable tax rate
            let applicableTax = 0;
            for (const tier of this.config.antiWhale.taxRates) {
                if (totalEarnings > tier.threshold) {
                    applicableTax = tier.rate;
                } else {
                    break;
                }
            }

            if (applicableTax > 0) {
                const tax = reward * applicableTax;
                const afterTax = reward - tax;

                if (this.config.antiWhale.redistributionPool) {
                    this.addToRedistributionPool(tax);
                }

                console.log(`💸 Progressive tax applied: ${(applicableTax * 100).toFixed(0)}% (${tax.toFixed(6)} AEV)`);
                return afterTax;
            }

            return reward;
        },

        /**
         * APPLY CONTRIBUTION SCALING
         */
        applyContributionScaling(reward, address, context) {
            // Scale reward based on quality and quantity of contributions
            const contributionScore = this.getContributionScore(address);
            
            // Higher contribution score = higher multiplier (up to 1.5x)
            const scalingFactor = 1 + (contributionScore / 100) * 0.5;
            
            return reward * scalingFactor;
        },

        /**
         * APPLY TIME WEIGHTING
         */
        applyTimeWeighting(reward, address) {
            // Reward long-term participants
            const participationDays = this.getParticipationDays(address);
            
            // Gradually increase rewards up to 1.2x for long-term participants
            const timeMultiplier = Math.min(1.2, 1 + (participationDays / 365) * 0.2);
            
            return reward * timeMultiplier;
        },

        /**
         * APPLY REPUTATION MULTIPLIER
         */
        applyReputationMultiplier(reward, address) {
            // Reputation-based multiplier
            const reputation = this.getReputation(address);
            
            // Reputation ranges from 0-100, multiplier from 0.5x to 1.5x
            const repMultiplier = 0.5 + reputation / 100;
            
            return reward * repMultiplier;
        },

        /**
         * HELPER METHODS
         */

        getAddressBalance(address) {
            // Would integrate with actual balance system
            return 0;
        },

        getDailyEarnings(address) {
            const oneDayAgo = Date.now() - 86400000;
            return this.state.rewardHistory
                .filter(r => r.address === address && r.timestamp > oneDayAgo)
                .reduce((sum, r) => sum + r.amount, 0);
        },

        getTotalDailyRewards() {
            const oneDayAgo = Date.now() - 86400000;
            return this.state.rewardHistory
                .filter(r => r.timestamp > oneDayAgo)
                .reduce((sum, r) => sum + r.amount, 0);
        },

        getContributionScore(address) {
            // Calculate based on quality and quantity of contributions
            return 50; // Placeholder
        },

        getParticipationDays(address) {
            // Calculate days since first contribution
            return 0; // Placeholder
        },

        getReputation(address) {
            // Get reputation score (0-100)
            return 50; // Placeholder
        },

        addToRedistributionPool(amount) {
            // Add to pool for redistribution to smaller participants
            console.log(`💧 Added ${amount.toFixed(6)} AEV to redistribution pool`);
        },

        recordReward(address, type, amount, baseAmount) {
            this.state.rewardHistory.push({
                address,
                type,
                amount,
                baseAmount,
                timestamp: Date.now()
            });

            // Keep history manageable
            if (this.state.rewardHistory.length > 10000) {
                this.state.rewardHistory = this.state.rewardHistory.slice(-5000);
            }
        },

        /**
         * SETUP MONITORING
         */
        setupMonitoring() {
            // Update network age daily
            setInterval(() => {
                this.state.networkAge = Math.floor((Date.now() - this.getNetworkLaunchDate()) / 86400000);
                this.updateNetworkMaturity();
                this.saveNetworkState();
            }, 86400000); // 24 hours
        },

        getNetworkLaunchDate() {
            // Would be set to actual launch date
            return Date.now() - (this.state.networkAge * 86400000);
        },

        /**
         * INTEGRATE WITH AEVCOIN
         */
        integrateWithAevCoin() {
            if (!window.AevCoinIntegration) {
                console.warn('⚠️ AevCoin Integration not available');
                return;
            }

            // Intercept reward calculations
            const originalAddReward = window.AevCoinIntegration.addReward;
            
            window.AevCoinIntegration.addReward = async (reward) => {
                // Apply adaptive calculations
                const adaptiveAmount = this.calculateAdaptiveReward(
                    reward.type,
                    reward.amount,
                    window.AevCoinIntegration.state.walletAddress,
                    reward.details
                );

                reward.amount = adaptiveAmount;
                reward.adaptive = true;

                return originalAddReward.call(window.AevCoinIntegration, reward);
            };

            console.log('✅ Integrated with AevCoin system');
        },

        /**
         * CREATE UI
         */
        createAdaptiveRewardUI() {
            const uiHTML = `
                <div id="adaptiveRewardPanel" style="display: none; position: fixed; right: 20px; bottom: 20px; width: 350px; background: linear-gradient(135deg, #1a1a2e 0%, #2d2d44 100%); border: 2px solid #ff9f0a; border-radius: 12px; padding: 20px; z-index: 9997; box-shadow: 0 4px 20px rgba(255, 159, 10, 0.3); color: white;">
                    <h3 style="margin: 0 0 15px 0; font-size: 18px;">📈 Adaptive Rewards</h3>
                    
                    <div style="background: rgba(255, 159, 10, 0.1); padding: 12px; border-radius: 8px; margin-bottom: 12px; font-size: 13px;">
                        <div><strong>Network Maturity:</strong> <span id="adapt_maturity">0%</span></div>
                        <div><strong>Network Age:</strong> <span id="adapt_age">0</span> days</div>
                        <div><strong>Multiplier:</strong> <span id="adapt_multiplier">1.0x</span></div>
                        <div><strong>Whales Detected:</strong> <span id="adapt_whales">0</span></div>
                    </div>

                    <button onclick="window.AdaptiveRewardModel.showDetails()" style="width: 100%; padding: 10px; background: rgba(255, 159, 10, 0.2); border: 1px solid rgba(255, 159, 10, 0.3); border-radius: 8px; color: white; cursor: pointer; font-weight: 600; font-size: 13px;">
                        📊 View Details
                    </button>
                </div>
            `;

            document.body.insertAdjacentHTML('beforeend', uiHTML);

            // Show panel after a delay
            setTimeout(() => {
                document.getElementById('adaptiveRewardPanel').style.display = 'block';
            }, 3000);

            // Update UI periodically
            setInterval(() => this.updateUI(), 5000);
        },

        /**
         * UPDATE UI
         */
        updateUI() {
            const maturityEl = document.getElementById('adapt_maturity');
            const ageEl = document.getElementById('adapt_age');
            const multiplierEl = document.getElementById('adapt_multiplier');
            const whalesEl = document.getElementById('adapt_whales');

            if (maturityEl) maturityEl.textContent = (this.state.networkMaturity * 100).toFixed(1) + '%';
            if (ageEl) ageEl.textContent = this.state.networkAge;
            if (multiplierEl) multiplierEl.textContent = this.getMaturityMultiplier().toFixed(2) + 'x';
            if (whalesEl) whalesEl.textContent = this.state.whaleAddresses.size;
        },

        /**
         * SHOW DETAILS
         */
        showDetails() {
            const details = `
ADAPTIVE REWARD MODEL DETAILS

Network Status:
- Age: ${this.state.networkAge} days
- Maturity: ${(this.state.networkMaturity * 100).toFixed(1)}%
- Multiplier: ${this.getMaturityMultiplier().toFixed(2)}x

Anti-Whale Status:
- Whales Detected: ${this.state.whaleAddresses.size}
- Max Daily Earnings: ${this.config.antiWhale.maxDailyEarnings} AEV
- Progressive Tax: ${this.config.antiWhale.progressiveTax ? 'Enabled' : 'Disabled'}

Reward Ranges:
${Object.entries(this.config.rewardLimits).map(([type, limits]) => 
    `- ${type}: ${limits.min}-${limits.max} AEV (base: ${limits.base})`
).join('\n')}
            `;

            console.log(details);
            alert('Reward model details logged to console (F12)');
        },

        /**
         * GET STATUS
         */
        getStatus() {
            return {
                initialized: this.state.initialized,
                networkAge: this.state.networkAge,
                networkMaturity: this.state.networkMaturity,
                whales: this.state.whaleAddresses.size
            };
        }
    };

    // Auto-initialize
    if (document.readyState === 'loading') {
        document.addEventListener('DOMContentLoaded', () => {
            AdaptiveRewardModel.init();
        });
    } else {
        AdaptiveRewardModel.init();
    }

    // Export globally
    window.AdaptiveRewardModel = AdaptiveRewardModel;

    console.log('✅ Adaptive Reward Model loaded');
    console.log('📈 Features: Min/max bounds, Network maturity, Anti-whale, Progressive tax');

})();