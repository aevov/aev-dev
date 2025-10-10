/**
 * Resize Observer Manager
 * Centralized management of ResizeObserver instances
 * Critical for responsive layouts and performance monitoring
 */

import { createLogger } from '../utils/logger.js';

const logger = createLogger('ResizeObserverManager');

class ResizeObserverManager {
  constructor() {
    this.observers = new Map();
    this.callbacks = new Map();
    this.observedElements = new WeakMap();
    this.instanceCounter = 0;
    this.initialized = false;

    logger.debug('ResizeObserverManager created');
  }

  /**
   * Initialize the manager
   */
  initialize() {
    if (this.initialized) {
      logger.warn('Already initialized');
      return;
    }

    // Check browser support
    if (!('ResizeObserver' in window)) {
      logger.error('ResizeObserver not supported in this browser');
      return false;
    }

    this.initialized = true;
    logger.success('Initialized successfully');
    return true;
  }

  /**
   * Create a new ResizeObserver
   * @param {Function} callback - Callback function
   * @returns {string} Observer ID
   */
  createObserver(callback) {
    const observerId = `resize_observer_${this.instanceCounter++}`;

    const observer = new ResizeObserver((entries, obs) => {
      entries.forEach((entry) => {
        const elementCallbacks = this.observedElements.get(entry.target);
        if (elementCallbacks && elementCallbacks.has(observerId)) {
          const cb = elementCallbacks.get(observerId);
          cb(entry, obs);
        }
      });

      // Also call the main callback
      callback(entries, observer);
    });

    this.observers.set(observerId, {
      observer,
      elementCount: 0,
    });

    this.callbacks.set(observerId, callback);

    logger.debug(`Created resize observer: ${observerId}`);
    return observerId;
  }

  /**
   * Observe an element
   * @param {string} observerId - Observer ID
   * @param {HTMLElement} element - Element to observe
   * @param {Function} elementCallback - Optional per-element callback
   */
  observe(observerId, element, elementCallback = null) {
    const observerData = this.observers.get(observerId);

    if (!observerData) {
      logger.error(`Observer not found: ${observerId}`);
      return false;
    }

    // Track callbacks per element
    if (!this.observedElements.has(element)) {
      this.observedElements.set(element, new Map());
    }

    const elementCallbacks = this.observedElements.get(element);
    elementCallbacks.set(observerId, elementCallback || this.callbacks.get(observerId));

    observerData.observer.observe(element);
    observerData.elementCount++;

    logger.debug(`Observing element resize with ${observerId}`);
    return true;
  }

  /**
   * Unobserve an element
   */
  unobserve(observerId, element) {
    const observerData = this.observers.get(observerId);

    if (!observerData) {
      return false;
    }

    observerData.observer.unobserve(element);
    observerData.elementCount--;

    const elementCallbacks = this.observedElements.get(element);
    if (elementCallbacks) {
      elementCallbacks.delete(observerId);
    }

    logger.debug(`Unobserving element resize from ${observerId}`);
    return true;
  }

  /**
   * Disconnect an observer
   */
  disconnect(observerId) {
    const observerData = this.observers.get(observerId);

    if (!observerData) {
      return false;
    }

    observerData.observer.disconnect();
    this.observers.delete(observerId);
    this.callbacks.delete(observerId);

    logger.debug(`Disconnected resize observer: ${observerId}`);
    return true;
  }

  /**
   * Disconnect all observers
   */
  disconnectAll() {
    this.observers.forEach((data, id) => {
      data.observer.disconnect();
    });

    this.observers.clear();
    this.callbacks.clear();

    logger.info('Disconnected all resize observers');
  }

  /**
   * Get observer statistics
   */
  getStats() {
    const stats = {
      totalObservers: this.observers.size,
      observers: [],
    };

    this.observers.forEach((data, id) => {
      stats.observers.push({
        id,
        elementCount: data.elementCount,
      });
    });

    return stats;
  }

  /**
   * Helper: Watch element size changes with debouncing
   */
  watchSize(element, callback, debounceMs = 100) {
    let timeoutId = null;
    let lastSize = null;

    const observerId = this.createObserver((entries) => {
      entries.forEach((entry) => {
        if (entry.target === element) {
          clearTimeout(timeoutId);

          timeoutId = setTimeout(() => {
            const size = {
              width: entry.contentRect.width,
              height: entry.contentRect.height,
            };

            // Only call if size actually changed
            if (
              !lastSize ||
              lastSize.width !== size.width ||
              lastSize.height !== size.height
            ) {
              lastSize = size;
              callback(size, entry);
            }
          }, debounceMs);
        }
      });
    });

    this.observe(observerId, element);
    logger.debug('Watching element size changes');
    return observerId;
  }

  /**
   * Helper: Responsive breakpoint detection
   */
  onBreakpoint(element, breakpoints, callback) {
    let currentBreakpoint = null;

    const observerId = this.createObserver((entries) => {
      entries.forEach((entry) => {
        if (entry.target === element) {
          const width = entry.contentRect.width;

          // Find matching breakpoint
          const matchedBreakpoint = Object.keys(breakpoints)
            .reverse()
            .find((bp) => width >= breakpoints[bp]);

          if (matchedBreakpoint !== currentBreakpoint) {
            currentBreakpoint = matchedBreakpoint;
            callback(matchedBreakpoint, width);
          }
        }
      });
    });

    this.observe(observerId, element);
    logger.info('Breakpoint detection setup complete');
    return observerId;
  }
}

// Create singleton instance
const resizeObserverManager = new ResizeObserverManager();

export default resizeObserverManager;
export { ResizeObserverManager };
