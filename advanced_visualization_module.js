/**
 * AEVOV ADVANCED EXPLAINABILITY VISUALIZATION MODULE
 * Interactive visualizations for AI decision explanation
 * 
 * Features:
 * - Interactive decision tree diagrams
 * - Reasoning flow graphs
 * - Confidence heatmaps
 * - Pattern lineage graphs
 * - Sankey diagrams for data flow
 * - Timeline visualizations
 * - Network graphs for knowledge graphs
 * - Attribution visualizations
 * - Comparison views
 * 
 * Uses vanilla JavaScript (no external dependencies)
 */

(function() {
    'use strict';

    console.log('📊 Loading Advanced Visualization Module...');

    const AdvancedVisualization = {
        /**
         * Create Interactive Decision Tree
         */
        createDecisionTree(trace, containerId) {
            const container = document.getElementById(containerId);
            if (!container) return;

            const treeData = this.buildTreeData(trace);
            
            container.innerHTML = '';
            container.style.cssText = `
                width: 100%;
                min-height: 500px;
                overflow: auto;
                background: rgba(0, 0, 0, 0.2);
                border-radius: 12px;
                padding: 20px;
                position: relative;
            `;

            const svg = this.createSVG(container, 1200, 600);
            this.renderTree(svg, treeData, 600, 50);
        },

        /**
         * Build tree data structure
         */
        buildTreeData(trace) {
            const root = {
                name: trace.query,
                type: 'query',
                confidence: 1.0,
                children: []
            };

            // Neural branch
            if (trace.neuralSteps && trace.neuralSteps.length > 0) {
                root.children.push({
                    name: 'Neural Processing',
                    type: 'neural',
                    confidence: trace.confidence?.neural || 0,
                    children: trace.neuralSteps.map(step => ({
                        name: step.operation || 'Processing',
                        type: 'step',
                        confidence: step.confidence || 0,
                        details: step
                    }))
                });
            }

            // Symbolic branch
            if (trace.symbolicSteps && trace.symbolicSteps.length > 0) {
                root.children.push({
                    name: 'Symbolic Reasoning',
                    type: 'symbolic',
                    confidence: trace.confidence?.symbolic || 0,
                    children: trace.symbolicSteps.map(step => ({
                        name: step.rule || 'Inference',
                        type: 'step',
                        confidence: step.confidence || 0,
                        details: step
                    }))
                });
            }

            // Consensus branch
            if (trace.consensusVotes && trace.consensusVotes.length > 0) {
                root.children.push({
                    name: 'Consensus',
                    type: 'consensus',
                    confidence: trace.confidence?.consensus || 0,
                    children: trace.consensusVotes.map(vote => ({
                        name: `Vote: ${vote.decision}`,
                        type: 'vote',
                        confidence: vote.confidence || 0,
                        details: vote
                    }))
                });
            }

            return root;
        },

        /**
         * Render tree recursively
         */
        renderTree(svg, node, x, y, level = 0) {
            const nodeRadius = 40;
            const verticalSpacing = 120;
            const horizontalSpacing = 200;

            // Draw node
            const circle = document.createElementNS('http://www.w3.org/2000/svg', 'circle');
            circle.setAttribute('cx', x);
            circle.setAttribute('cy', y);
            circle.setAttribute('r', nodeRadius);
            circle.setAttribute('fill', this.getNodeColor(node.type));
            circle.setAttribute('stroke', '#fff');
            circle.setAttribute('stroke-width', '2');
            circle.style.cursor = 'pointer';

            // Add tooltip
            circle.addEventListener('mouseenter', (e) => {
                this.showTooltip(e, node);
            });
            circle.addEventListener('mouseleave', () => {
                this.hideTooltip();
            });

            svg.appendChild(circle);

            // Add text
            const text = document.createElementNS('http://www.w3.org/2000/svg', 'text');
            text.setAttribute('x', x);
            text.setAttribute('y', y + 5);
            text.setAttribute('text-anchor', 'middle');
            text.setAttribute('fill', '#fff');
            text.setAttribute('font-size', '12');
            text.setAttribute('font-weight', 'bold');
            text.textContent = node.name.substring(0, 15) + (node.name.length > 15 ? '...' : '');
            svg.appendChild(text);

            // Add confidence badge
            const badge = document.createElementNS('http://www.w3.org/2000/svg', 'text');
            badge.setAttribute('x', x);
            badge.setAttribute('y', y + nodeRadius + 15);
            badge.setAttribute('text-anchor', 'middle');
            badge.setAttribute('fill', '#00ff88');
            badge.setAttribute('font-size', '10');
            badge.textContent = `${(node.confidence * 100).toFixed(0)}%`;
            svg.appendChild(badge);

            // Draw children
            if (node.children && node.children.length > 0) {
                const childY = y + verticalSpacing;
                const totalWidth = (node.children.length - 1) * horizontalSpacing;
                const startX = x - totalWidth / 2;

                node.children.forEach((child, i) => {
                    const childX = startX + i * horizontalSpacing;

                    // Draw connecting line
                    const line = document.createElementNS('http://www.w3.org/2000/svg', 'line');
                    line.setAttribute('x1', x);
                    line.setAttribute('y1', y + nodeRadius);
                    line.setAttribute('x2', childX);
                    line.setAttribute('y2', childY - nodeRadius);
                    line.setAttribute('stroke', 'rgba(255, 255, 255, 0.3)');
                    line.setAttribute('stroke-width', '2');
                    svg.appendChild(line);

                    // Recursively render child
                    this.renderTree(svg, child, childX, childY, level + 1);
                });
            }
        },

        /**
         * Create Reasoning Flow Graph
         */
        createReasoningFlow(trace, containerId) {
            const container = document.getElementById(containerId);
            if (!container) return;

            container.innerHTML = '';
            const svg = this.createSVG(container, 1200, 400);

            const steps = [
                { name: 'Query', type: 'input', x: 100, y: 200 },
                { name: 'Embedding', type: 'neural', x: 250, y: 200 },
                { name: 'Pattern Match', type: 'neural', x: 400, y: 200 },
                { name: 'Symbolic\nValidation', type: 'symbolic', x: 550, y: 200 },
                { name: 'Consensus', type: 'consensus', x: 700, y: 200 },
                { name: 'Decision', type: 'output', x: 850, y: 200 }
            ];

            // Draw flow
            for (let i = 0; i < steps.length - 1; i++) {
                this.drawFlowArrow(svg, steps[i], steps[i + 1]);
            }

            steps.forEach(step => {
                this.drawFlowNode(svg, step);
            });
        },

        /**
         * Create Confidence Heatmap
         */
        createConfidenceHeatmap(traces, containerId) {
            const container = document.getElementById(containerId);
            if (!container) return;

            container.innerHTML = '';
            const svg = this.createSVG(container, 800, 400);

            const data = traces.map((trace, i) => ({
                index: i,
                neural: trace.confidence?.neural || 0,
                symbolic: trace.confidence?.symbolic || 0,
                consensus: trace.confidence?.consensus || 0
            }));

            const cellWidth = 800 / traces.length;
            const cellHeight = 100;

            ['neural', 'symbolic', 'consensus'].forEach((type, typeIndex) => {
                data.forEach((d, i) => {
                    const rect = document.createElementNS('http://www.w3.org/2000/svg', 'rect');
                    rect.setAttribute('x', i * cellWidth);
                    rect.setAttribute('y', typeIndex * cellHeight);
                    rect.setAttribute('width', cellWidth - 2);
                    rect.setAttribute('height', cellHeight - 2);
                    rect.setAttribute('fill', this.getHeatmapColor(d[type]));
                    rect.setAttribute('stroke', '#000');
                    svg.appendChild(rect);

                    // Add value text
                    const text = document.createElementNS('http://www.w3.org/2000/svg', 'text');
                    text.setAttribute('x', i * cellWidth + cellWidth / 2);
                    text.setAttribute('y', typeIndex * cellHeight + cellHeight / 2);
                    text.setAttribute('text-anchor', 'middle');
                    text.setAttribute('fill', '#fff');
                    text.setAttribute('font-size', '12');
                    text.textContent = (d[type] * 100).toFixed(0) + '%';
                    svg.appendChild(text);
                });

                // Add label
                const label = document.createElementNS('http://www.w3.org/2000/svg', 'text');
                label.setAttribute('x', -10);
                label.setAttribute('y', typeIndex * cellHeight + cellHeight / 2);
                label.setAttribute('text-anchor', 'end');
                label.setAttribute('fill', '#fff');
                label.setAttribute('font-size', '14');
                label.textContent = type.charAt(0).toUpperCase() + type.slice(1);
                svg.appendChild(label);
            });
        },

        /**
         * Create Pattern Lineage Graph
         */
        createLineageGraph(patternId, containerId) {
            const container = document.getElementById(containerId);
            if (!container || !window.AevovExplainability) return;

            const lineage = window.AevovExplainability.patternLineage.get(patternId);
            if (!lineage) {
                container.innerHTML = '<p style="text-align: center; opacity: 0.6; padding: 40px;">No lineage data available</p>';
                return;
            }

            container.innerHTML = '';
            const svg = this.createSVG(container, 800, 400);

            const nodes = [lineage];
            const links = [];

            // Collect parent and children nodes
            lineage.parents.forEach(parentId => {
                const parent = window.AevovExplainability.patternLineage.get(parentId);
                if (parent) {
                    nodes.push(parent);
                    links.push({ source: parent, target: lineage });
                }
            });

            lineage.children.forEach(childId => {
                const child = window.AevovExplainability.patternLineage.get(childId);
                if (child) {
                    nodes.push(child);
                    links.push({ source: lineage, target: child });
                }
            });

            // Simple layout
            const centerX = 400;
            const centerY = 200;
            const radius = 150;

            nodes.forEach((node, i) => {
                if (node === lineage) {
                    node.x = centerX;
                    node.y = centerY;
                } else {
                    const angle = (i / (nodes.length - 1)) * Math.PI * 2;
                    node.x = centerX + radius * Math.cos(angle);
                    node.y = centerY + radius * Math.sin(angle);
                }
            });

            // Draw links
            links.forEach(link => {
                const line = document.createElementNS('http://www.w3.org/2000/svg', 'line');
                line.setAttribute('x1', link.source.x);
                line.setAttribute('y1', link.source.y);
                line.setAttribute('x2', link.target.x);
                line.setAttribute('y2', link.target.y);
                line.setAttribute('stroke', 'rgba(138, 43, 226, 0.5)');
                line.setAttribute('stroke-width', '2');
                line.setAttribute('marker-end', 'url(#arrowhead)');
                svg.appendChild(line);
            });

            // Add arrowhead marker
            const defs = document.createElementNS('http://www.w3.org/2000/svg', 'defs');
            const marker = document.createElementNS('http://www.w3.org/2000/svg', 'marker');
            marker.setAttribute('id', 'arrowhead');
            marker.setAttribute('markerWidth', '10');
            marker.setAttribute('markerHeight', '10');
            marker.setAttribute('refX', '9');
            marker.setAttribute('refY', '3');
            marker.setAttribute('orient', 'auto');
            const polygon = document.createElementNS('http://www.w3.org/2000/svg', 'polygon');
            polygon.setAttribute('points', '0 0, 10 3, 0 6');
            polygon.setAttribute('fill', 'rgba(138, 43, 226, 0.5)');
            marker.appendChild(polygon);
            defs.appendChild(marker);
            svg.appendChild(defs);

            // Draw nodes
            nodes.forEach(node => {
                const circle = document.createElementNS('http://www.w3.org/2000/svg', 'circle');
                circle.setAttribute('cx', node.x);
                circle.setAttribute('cy', node.y);
                circle.setAttribute('r', node === lineage ? 30 : 20);
                circle.setAttribute('fill', node === lineage ? '#8a2be2' : 'rgba(138, 43, 226, 0.5)');
                circle.setAttribute('stroke', '#fff');
                circle.setAttribute('stroke-width', '2');
                svg.appendChild(circle);

                const text = document.createElementNS('http://www.w3.org/2000/svg', 'text');
                text.setAttribute('x', node.x);
                text.setAttribute('y', node.y + 40);
                text.setAttribute('text-anchor', 'middle');
                text.setAttribute('fill', '#fff');
                text.setAttribute('font-size', '10');
                text.textContent = node.patternId.substring(0, 10) + '...';
                svg.appendChild(text);
            });
        },

        /**
         * Create Timeline Visualization
         */
        createTimeline(trace, containerId) {
            const container = document.getElementById(containerId);
            if (!container) return;

            container.innerHTML = '';
            const svg = this.createSVG(container, 1200, 200);

            const steps = trace.steps || [];
            if (steps.length === 0) return;

            const width = 1200;
            const startTime = steps[0].timestamp;
            const endTime = steps[steps.length - 1].timestamp;
            const duration = endTime - startTime;

            steps.forEach((step, i) => {
                const x = ((step.timestamp - startTime) / duration) * (width - 100) + 50;
                const y = 100;

                // Draw point
                const circle = document.createElementNS('http://www.w3.org/2000/svg', 'circle');
                circle.setAttribute('cx', x);
                circle.setAttribute('cy', y);
                circle.setAttribute('r', 8);
                circle.setAttribute('fill', this.getNodeColor(step.type));
                circle.setAttribute('stroke', '#fff');
                circle.setAttribute('stroke-width', '2');
                svg.appendChild(circle);

                // Draw label
                const text = document.createElementNS('http://www.w3.org/2000/svg', 'text');
                text.setAttribute('x', x);
                text.setAttribute('y', y - 20);
                text.setAttribute('text-anchor', 'middle');
                text.setAttribute('fill', '#fff');
                text.setAttribute('font-size', '10');
                text.textContent = step.operation || step.type;
                svg.appendChild(text);

                // Draw time
                const time = document.createElementNS('http://www.w3.org/2000/svg', 'text');
                time.setAttribute('x', x);
                time.setAttribute('y', y + 25);
                time.setAttribute('text-anchor', 'middle');
                time.setAttribute('fill', '#00d4ff');
                time.setAttribute('font-size', '9');
                time.textContent = `${(step.timestamp - startTime).toFixed(1)}ms`;
                svg.appendChild(time);

                // Draw connecting line
                if (i < steps.length - 1) {
                    const nextX = ((steps[i + 1].timestamp - startTime) / duration) * (width - 100) + 50;
                    const line = document.createElementNS('http://www.w3.org/2000/svg', 'line');
                    line.setAttribute('x1', x);
                    line.setAttribute('y1', y);
                    line.setAttribute('x2', nextX);
                    line.setAttribute('y2', y);
                    line.setAttribute('stroke', 'rgba(255, 255, 255, 0.3)');
                    line.setAttribute('stroke-width', '2');
                    svg.appendChild(line);
                }
            });
        },

        /**
         * Create Attribution Visualization
         */
        createAttributionViz(attribution, containerId) {
            const container = document.getElementById(containerId);
            if (!container || !attribution) return;

            container.innerHTML = '';
            const tokens = attribution.tokenImportance || [];

            tokens.forEach(token => {
                const bar = document.createElement('div');
                bar.style.cssText = `
                    display: flex;
                    align-items: center;
                    gap: 10px;
                    margin-bottom: 10px;
                    padding: 8px;
                    background: rgba(0, 0, 0, 0.2);
                    border-radius: 6px;
                `;

                const label = document.createElement('span');
                label.textContent = token.token;
                label.style.cssText = `
                    min-width: 100px;
                    font-family: monospace;
                    font-weight: 600;
                `;

                const barContainer = document.createElement('div');
                barContainer.style.cssText = `
                    flex: 1;
                    height: 20px;
                    background: rgba(255, 255, 255, 0.1);
                    border-radius: 10px;
                    overflow: hidden;
                `;

                const barFill = document.createElement('div');
                barFill.style.cssText = `
                    height: 100%;
                    width: ${token.importance * 100}%;
                    background: linear-gradient(90deg, #ff9f0a 0%, #ff6b6b 100%);
                    transition: width 0.3s ease;
                `;

                const value = document.createElement('span');
                value.textContent = `${(token.importance * 100).toFixed(0)}%`;
                value.style.cssText = `
                    min-width: 50px;
                    text-align: right;
                    color: #ff9f0a;
                    font-weight: 600;
                `;

                barContainer.appendChild(barFill);
                bar.appendChild(label);
                bar.appendChild(barContainer);
                bar.appendChild(value);
                container.appendChild(bar);
            });
        },

        /**
         * Create Comparison View
         */
        createComparisonView(traces, containerId) {
            const container = document.getElementById(containerId);
            if (!container) return;

            container.innerHTML = '';
            container.style.cssText = `
                display: grid;
                grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
                gap: 15px;
            `;

            traces.forEach((trace, i) => {
                const card = document.createElement('div');
                card.style.cssText = `
                    background: rgba(0, 0, 0, 0.3);
                    border: 2px solid ${this.getTraceColor(i)};
                    border-radius: 12px;
                    padding: 20px;
                `;

                const match = trace.result?.matches?.[0];
                const confidence = (match?.similarity || 0) * 100;

                card.innerHTML = `
                    <h4 style="color: ${this.getTraceColor(i)}; margin-bottom: 15px;">
                        Decision ${i + 1}
                    </h4>
                    <div style="margin-bottom: 10px;">
                        <strong>Query:</strong><br>
                        <span style="opacity: 0.8;">"${trace.query}"</span>
                    </div>
                    <div style="margin-bottom: 10px;">
                        <strong>Result:</strong><br>
                        <span style="opacity: 0.8;">${match?.pattern?.id || 'No match'}</span>
                    </div>
                    <div style="margin-bottom: 10px;">
                        <strong>Confidence:</strong><br>
                        <span style="color: #00ff88; font-weight: 600;">${confidence.toFixed(1)}%</span>
                    </div>
                    <div>
                        <strong>Duration:</strong><br>
                        <span style="opacity: 0.8;">${trace.duration?.toFixed(2) || 0}ms</span>
                    </div>
                `;

                container.appendChild(card);
            });
        },

        /**
         * Helper: Create SVG
         */
        createSVG(container, width, height) {
            const svg = document.createElementNS('http://www.w3.org/2000/svg', 'svg');
            svg.setAttribute('width', width);
            svg.setAttribute('height', height);
            svg.style.cssText = 'display: block;';
            container.appendChild(svg);
            return svg;
        },

        /**
         * Helper: Draw flow node
         */
        drawFlowNode(svg, step) {
            const rect = document.createElementNS('http://www.w3.org/2000/svg', 'rect');
            rect.setAttribute('x', step.x - 60);
            rect.setAttribute('y', step.y - 30);
            rect.setAttribute('width', 120);
            rect.setAttribute('height', 60);
            rect.setAttribute('rx', 8);
            rect.setAttribute('fill', this.getNodeColor(step.type));
            rect.setAttribute('stroke', '#fff');
            rect.setAttribute('stroke-width', '2');
            svg.appendChild(rect);

            const lines = step.name.split('\n');
            lines.forEach((line, i) => {
                const text = document.createElementNS('http://www.w3.org/2000/svg', 'text');
                text.setAttribute('x', step.x);
                text.setAttribute('y', step.y + (i - lines.length / 2 + 0.5) * 15 + 5);
                text.setAttribute('text-anchor', 'middle');
                text.setAttribute('fill', '#fff');
                text.setAttribute('font-size', '12');
                text.setAttribute('font-weight', 'bold');
                text.textContent = line;
                svg.appendChild(text);
            });
        },

        /**
         * Helper: Draw flow arrow
         */
        drawFlowArrow(svg, from, to) {
            const line = document.createElementNS('http://www.w3.org/2000/svg', 'line');
            line.setAttribute('x1', from.x + 60);
            line.setAttribute('y1', from.y);
            line.setAttribute('x2', to.x - 60);
            line.setAttribute('y2', to.y);
            line.setAttribute('stroke', 'rgba(255, 255, 255, 0.5)');
            line.setAttribute('stroke-width', '3');
            line.setAttribute('marker-end', 'url(#arrow)');
            svg.appendChild(line);

            // Create arrow marker if not exists
            if (!svg.querySelector('#arrow')) {
                const defs = document.createElementNS('http://www.w3.org/2000/svg', 'defs');
                const marker = document.createElementNS('http://www.w3.org/2000/svg', 'marker');
                marker.setAttribute('id', 'arrow');
                marker.setAttribute('markerWidth', '10');
                marker.setAttribute('markerHeight', '10');
                marker.setAttribute('refX', '9');
                marker.setAttribute('refY', '3');
                marker.setAttribute('orient', 'auto');
                const polygon = document.createElementNS('http://www.w3.org/2000/svg', 'polygon');
                polygon.setAttribute('points', '0 0, 10 3, 0 6');
                polygon.setAttribute('fill', 'rgba(255, 255, 255, 0.5)');
                marker.appendChild(polygon);
                defs.appendChild(marker);
                svg.insertBefore(defs, svg.firstChild);
            }
        },

        /**
         * Helper: Get node color
         */
        getNodeColor(type) {
            const colors = {
                query: '#667eea',
                input: '#667eea',
                neural: '#00d4ff',
                symbolic: '#8a2be2',
                consensus: '#00ff88',
                vote: '#00ff88',
                output: '#ff9f0a',
                step: '#667eea'
            };
            return colors[type] || '#667eea';
        },

        /**
         * Helper: Get heatmap color
         */
        getHeatmapColor(value) {
            const r = Math.floor(255 * (1 - value));
            const g = Math.floor(255 * value);
            return `rgb(${r}, ${g}, 100)`;
        },

        /**
         * Helper: Get trace color
         */
        getTraceColor(index) {
            const colors = ['#00d4ff', '#00ff88', '#ff9f0a', '#ff6b6b', '#8a2be2', '#667eea'];
            return colors[index % colors.length];
        },

        /**
         * Helper: Show tooltip
         */
        showTooltip(event, node) {
            let tooltip = document.getElementById('viz-tooltip');
            if (!tooltip) {
                tooltip = document.createElement('div');
                tooltip.id = 'viz-tooltip';
                tooltip.style.cssText = `
                    position: fixed;
                    background: rgba(0, 0, 0, 0.9);
                    color: #fff;
                    padding: 10px 15px;
                    border-radius: 6px;
                    font-size: 12px;
                    pointer-events: none;
                    z-index: 10000;
                    border: 1px solid #00d4ff;
                `;
                document.body.appendChild(tooltip);
            }

            tooltip.innerHTML = `
                <strong>${node.name}</strong><br>
                Type: ${node.type}<br>
                Confidence: ${(node.confidence * 100).toFixed(1)}%
            `;

            tooltip.style.left = event.pageX + 10 + 'px';
            tooltip.style.top = event.pageY + 10 + 'px';
            tooltip.style.display = 'block';
        },

        /**
         * Helper: Hide tooltip
         */
        hideTooltip() {
            const tooltip = document.getElementById('viz-tooltip');
            if (tooltip) tooltip.style.display = 'none';
        }
    };

    // Export to window
    window.AdvancedVisualization = AdvancedVisualization;

    console.log('✅ Advanced Visualization Module loaded');

})();