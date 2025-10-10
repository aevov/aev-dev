/**
 * Mutation Observer Manager
 * Centralized management of MutationObserver instances
 * Critical for DOM change detection and dynamic content handling
 */

import { createLogger } from '../utils/logger.js';

const logger = createLogger('MutationObserverManager');

class MutationObserverManager {
  constructor() {
    this.observers = new Map();
    this.callbacks = new Map();
    this.instanceCounter = 0;
    this.initialized = false;

    logger.debug('MutationObserverManager created');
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
    if (!('MutationObserver' in window)) {
      logger.error('MutationObserver not supported in this browser');
      return false;
    }

    this.initialized = true;
    logger.success('Initialized successfully');
    return true;
  }

  /**
   * Create a new MutationObserver
   * @param {Function} callback - Callback function
   * @param {Object} options - Observer options
   * @returns {string} Observer ID
   */
  createObserver(callback, options = {}) {
    const observerId = `mutation_observer_${this.instanceCounter++}`;

    const defaultOptions = {
      childList: true,
      attributes: true,
      characterData: true,
      subtree: false,
      attributeOldValue: false,
      characterDataOldValue: false,
    };

    const mergedOptions = { ...defaultOptions, ...options };

    const observer = new MutationObserver((mutations, obs) => {
      callback(mutations, obs);
    });

    this.observers.set(observerId, {
      observer,
      options: mergedOptions,
      target: null,
      mutationCount: 0,
    });

    this.callbacks.set(observerId, callback);

    logger.debug(`Created mutation observer: ${observerId}`);
    return observerId;
  }

  /**
   * Observe a target element
   * @param {string} observerId - Observer ID
   * @param {HTMLElement} target - Target element to observe
   * @param {Object} options - Optional override options
   */
  observe(observerId, target, options = null) {
    const observerData = this.observers.get(observerId);

    if (!observerData) {
      logger.error(`Observer not found: ${observerId}`);
      return false;
    }

    const observeOptions = options || observerData.options;

    observerData.observer.observe(target, observeOptions);
    observerData.target = target;

    logger.debug(`Observing mutations on target with ${observerId}`);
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

    logger.debug(`Disconnected mutation observer: ${observerId}`);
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

    logger.info('Disconnected all mutation observers');
  }

  /**
   * Get pending mutations for an observer
   */
  takeRecords(observerId) {
    const observerData = this.observers.get(observerId);

    if (!observerData) {
      return [];
    }

    return observerData.observer.takeRecords();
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
        mutationCount: data.mutationCount,
        hasTarget: !!data.target,
        options: data.options,
      });
    });

    return stats;
  }

  /**
   * Helper: Watch for new elements matching selector
   */
  watchForElements(selector, callback, options = {}) {
    const observerId = this.createObserver(
      (mutations) => {
        mutations.forEach((mutation) => {
          if (mutation.type === 'childList') {
            mutation.addedNodes.forEach((node) => {
              if (node.nodeType === Node.ELEMENT_NODE) {
                if (node.matches(selector)) {
                  callback(node);
                }

                // Check children
                const children = node.querySelectorAll(selector);
                children.forEach((child) => callback(child));
              }
            });
          }
        });
      },
      { childList: true, subtree: true, ...options }
    );

    const target = options.target || document.body;
    this.observe(observerId, target);

    logger.info(`Watching for elements: ${selector}`);
    return observerId;
  }

  /**
   * Helper: Watch for attribute changes
   */
  watchAttributes(element, attributeNames, callback, options = {}) {
    const observerId = this.createObserver(
      (mutations) => {
        mutations.forEach((mutation) => {
          if (mutation.type === 'attributes') {
            const attributeName = mutation.attributeName;

            if (!attributeNames || attributeNames.includes(attributeName)) {
              callback({
                element: mutation.target,
                attribute: attributeName,
                oldValue: mutation.oldValue,
                newValue: mutation.target.getAttribute(attributeName),
              });
            }
          }
        });
      },
      {
        attributes: true,
        attributeOldValue: true,
        attributeFilter: attributeNames,
        ...options,
      }
    );

    this.observe(observerId, element);

    logger.debug(`Watching attributes on element: ${attributeNames}`);
    return observerId;
  }

  /**
   * Helper: Watch for text content changes
   */
  watchTextContent(element, callback, options = {}) {
    const observerId = this.createObserver(
      (mutations) => {
        mutations.forEach((mutation) => {
          if (mutation.type === 'characterData' || mutation.type === 'childList') {
            callback({
              element: mutation.target,
              oldValue: mutation.oldValue,
              newValue: mutation.target.textContent,
            });
          }
        });
      },
      {
        characterData: true,
        characterDataOldValue: true,
        childList: true,
        subtree: true,
        ...options,
      }
    );

    this.observe(observerId, element);

    logger.debug('Watching text content changes');
    return observerId;
  }

  /**
   * Helper: Detect when element is added to DOM
   */
  onElementAdded(element, callback) {
    // Check if already in DOM
    if (document.body.contains(element)) {
      callback(element);
      return null;
    }

    const observerId = this.createObserver(
      (mutations) => {
        mutations.forEach((mutation) => {
          if (mutation.type === 'childList') {
            mutation.addedNodes.forEach((node) => {
              if (node === element || node.contains(element)) {
                callback(element);
                this.disconnect(observerId);
              }
            });
          }
        });
      },
      { childList: true, subtree: true }
    );

    this.observe(observerId, document.body);
    return observerId;
  }

  /**
   * Helper: Detect when element is removed from DOM
   */
  onElementRemoved(element, callback) {
    const observerId = this.createObserver(
      (mutations) => {
        mutations.forEach((mutation) => {
          if (mutation.type === 'childList') {
            mutation.removedNodes.forEach((node) => {
              if (node === element || node.contains(element)) {
                callback(element);
                this.disconnect(observerId);
              }
            });
          }
        });
      },
      { childList: true, subtree: true }
    );

    this.observe(observerId, element.parentNode || document.body);
    return observerId;
  }
}

// Create singleton instance
const mutationObserverManager = new MutationObserverManager();

export default mutationObserverManager;
export { MutationObserverManager };
