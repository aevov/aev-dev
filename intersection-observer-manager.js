/**
 * Intersection Observer Manager
 * Centralized management of IntersectionObserver instances
 * Critical for performance optimization and lazy loading
 */

import { createLogger } from '../utils/logger.js';

const logger = createLogger('IntersectionObserverManager');

class IntersectionObserverManager {
  constructor() {
    this.observers = new Map();
    this.observedElements = new WeakMap();
    this.callbacks = new Map();
    this.instanceCounter = 0;
    this.initialized = false;

    logger.debug('IntersectionObserverManager created');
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
    if (!('IntersectionObserver' in window)) {
      logger.error('IntersectionObserver not supported in this browser');
      return false;
    }

    this.initialized = true;
    logger.success('Initialized successfully');
    return true;
  }

  /**
   * Create a new IntersectionObserver
   * @param {Function} callback - Callback function
   * @param {Object} options - Observer options
   * @returns {string} Observer ID
   */
  createObserver(callback, options = {}) {
    const observerId = `observer_${this.instanceCounter++}`;

    const defaultOptions = {
      root: null,
      rootMargin: '0px',
      threshold: [0, 0.25, 0.5, 0.75, 1.0],
    };

    const mergedOptions = { ...defaultOptions, ...options };

    const observer = new IntersectionObserver((entries, obs) => {
      entries.forEach((entry) => {
        const elementCallbacks = this.observedElements.get(entry.target);
        if (elementCallbacks && elementCallbacks.has(observerId)) {
          const cb = elementCallbacks.get(observerId);
          cb(entry, obs);
        }
      });

      // Also call the main callback
      callback(entries, observer);
    }, mergedOptions);

    this.observers.set(observerId, {
      observer,
      options: mergedOptions,
      elementCount: 0,
    });

    this.callbacks.set(observerId, callback);

    logger.debug(`Created observer: ${observerId}`);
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

    logger.debug(`Observing element with ${observerId}`);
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

    logger.debug(`Unobserving element from ${observerId}`);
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

    logger.debug(`Disconnected observer: ${observerId}`);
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

    logger.info('Disconnected all observers');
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
        options: data.options,
      });
    });

    return stats;
  }

  /**
   * Helper: Lazy load images using IntersectionObserver
   */
  lazyLoadImages(selector = 'img[data-src]', options = {}) {
    const observerId = this.createObserver(
      (entries) => {
        entries.forEach((entry) => {
          if (entry.isIntersecting) {
            const img = entry.target;
            const src = img.dataset.src;

            if (src) {
              img.src = src;
              img.removeAttribute('data-src');
              this.unobserve(observerId, img);
              logger.debug(`Lazy loaded image: ${src}`);
            }
          }
        });
      },
      { threshold: 0.01, ...options }
    );

    // Observe all matching images
    const images = document.querySelectorAll(selector);
    images.forEach((img) => this.observe(observerId, img));

    logger.info(`Lazy loading ${images.length} images`);
    return observerId;
  }

  /**
   * Helper: Trigger callback when element enters viewport
   */
  onEnterViewport(element, callback, options = {}) {
    const observerId = this.createObserver(
      (entries) => {
        entries.forEach((entry) => {
          if (entry.isIntersecting) {
            callback(entry);
            // Auto-disconnect after first trigger
            this.unobserve(observerId, entry.target);
          }
        });
      },
      { threshold: 0.1, ...options }
    );

    this.observe(observerId, element);
    return observerId;
  }

  /**
   * Helper: Infinite scroll
   */
  setupInfiniteScroll(sentinel, callback, options = {}) {
    const observerId = this.createObserver(
      (entries) => {
        entries.forEach((entry) => {
          if (entry.isIntersecting) {
            callback();
          }
        });
      },
      { threshold: 0.1, ...options }
    );

    this.observe(observerId, sentinel);
    logger.info('Infinite scroll setup complete');
    return observerId;
  }
}

// Create singleton instance
const intersectionObserverManager = new IntersectionObserverManager();

export default intersectionObserverManager;
export { IntersectionObserverManager };
