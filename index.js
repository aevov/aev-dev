/**
 * Observer Managers Index
 * Exports all observer managers
 */

import intersectionObserverManager, {
  IntersectionObserverManager,
} from './intersection-observer-manager.js';
import mutationObserverManager, { MutationObserverManager } from './mutation-observer-manager.js';
import resizeObserverManager, { ResizeObserverManager } from './resize-observer-manager.js';
import { createLogger } from '../utils/logger.js';

const logger = createLogger('ObserverManagers');

/**
 * Initialize all observer managers
 */
export function initializeObservers() {
  logger.info('Initializing all observer managers...');

  const results = {
    intersection: intersectionObserverManager.initialize(),
    mutation: mutationObserverManager.initialize(),
    resize: resizeObserverManager.initialize(),
  };

  const successCount = Object.values(results).filter(Boolean).length;
  logger.success(`Initialized ${successCount}/3 observer managers`);

  return results;
}

/**
 * Cleanup all observers
 */
export function cleanupObservers() {
  logger.info('Cleaning up all observers...');

  intersectionObserverManager.disconnectAll();
  mutationObserverManager.disconnectAll();
  resizeObserverManager.disconnectAll();

  logger.success('All observers cleaned up');
}

/**
 * Get combined statistics
 */
export function getObserverStats() {
  return {
    intersection: intersectionObserverManager.getStats(),
    mutation: mutationObserverManager.getStats(),
    resize: resizeObserverManager.getStats(),
  };
}

export {
  intersectionObserverManager,
  IntersectionObserverManager,
  mutationObserverManager,
  MutationObserverManager,
  resizeObserverManager,
  ResizeObserverManager,
};

export default {
  intersection: intersectionObserverManager,
  mutation: mutationObserverManager,
  resize: resizeObserverManager,
  initialize: initializeObservers,
  cleanup: cleanupObservers,
  getStats: getObserverStats,
};
