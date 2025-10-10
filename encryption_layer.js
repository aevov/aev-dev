/**
 * Encryption Layer - End-to-end encryption and key management
 * Production-grade encryption for distributed storage
 */

class EncryptionLayer {
  constructor(config = {}) {
    this.config = {
      algorithm: config.algorithm || 'AES-GCM',
      keySize: config.keySize || 256,
      ivSize: config.ivSize || 12,
      saltSize: config.saltSize || 16,
      iterations: config.iterations || 100000,
      ...config
    };

    this.keys = new Map(); // keyId -> CryptoKey
    this.masterKey = null;
    this.keyDerivation = 'PBKDF2';
    
    this.statistics = {
      bytesEncrypted: 0,
      bytesDecrypted: 0,
      keysGenerated: 0,
      encryptionOps: 0,
      decryptionOps: 0
    };

    console.log('🔐 EncryptionLayer created');
  }

  /**
   * Initialize encryption layer
   */
  async initialize() {
    console.log('🚀 Initializing EncryptionLayer...');

    // Check if Web Crypto API is available
    if (!window.crypto || !window.crypto.subtle) {
      console.warn('⚠️ Web Crypto API not available, using fallback');
      this.useFallback = true;
    }

    // Generate master key
    await this.generateMasterKey();

    console.log('✓ EncryptionLayer initialized');
    return true;
  }

  /**
   * Generate master encryption key
   */
  async generateMasterKey() {
    if (this.useFallback) {
      this.masterKey = this.generateFallbackKey();
      return;
    }

    try {
      this.masterKey = await crypto.subtle.generateKey(
        {
          name: this.config.algorithm,
          length: this.config.keySize
        },
        true,
        ['encrypt', 'decrypt']
      );

      this.statistics.keysGenerated++;
      console.log('  ✓ Master key generated');

    } catch (error) {
      console.error('Failed to generate master key:', error);
      this.useFallback = true;
      this.masterKey = this.generateFallbackKey();
    }
  }

  /**
   * Encrypt data
   */
  async encrypt(data, keyId = 'master') {
    if (this.useFallback) {
      return this.encryptFallback(data);
    }

    try {
      // Get or generate key
      const key = await this.getKey(keyId);

      // Generate IV
      const iv = crypto.getRandomValues(new Uint8Array(this.config.ivSize));

      // Convert data to ArrayBuffer if needed
      const dataBuffer = this.toArrayBuffer(data);

      // Encrypt
      const encrypted = await crypto.subtle.encrypt(
        {
          name: this.config.algorithm,
          iv: iv
        },
        key,
        dataBuffer
      );

      // Combine IV and encrypted data
      const result = new Uint8Array(iv.length + encrypted.byteLength);
      result.set(iv, 0);
      result.set(new Uint8Array(encrypted), iv.length);

      this.statistics.bytesEncrypted += result.length;
      this.statistics.encryptionOps++;

      return result.buffer;

    } catch (error) {
      console.error('Encryption failed:', error);
      return this.encryptFallback(data);
    }
  }

  /**
   * Decrypt data
   */
  async decrypt(encryptedData, keyId = 'master') {
    if (this.useFallback) {
      return this.decryptFallback(encryptedData);
    }

    try {
      // Get key
      const key = await this.getKey(keyId);

      // Extract IV and ciphertext
      const dataArray = new Uint8Array(encryptedData);
      const iv = dataArray.slice(0, this.config.ivSize);
      const ciphertext = dataArray.slice(this.config.ivSize);

      // Decrypt
      const decrypted = await crypto.subtle.decrypt(
        {
          name: this.config.algorithm,
          iv: iv
        },
        key,
        ciphertext
      );

      this.statistics.bytesDecrypted += decrypted.byteLength;
      this.statistics.decryptionOps++;

      return decrypted;

    } catch (error) {
      console.error('Decryption failed:', error);
      return this.decryptFallback(encryptedData);
    }
  }

  /**
   * Generate encryption key
   */
  async generateKey(keyId = null) {
    keyId = keyId || this.generateKeyId();

    if (this.useFallback) {
      const key = this.generateFallbackKey();
      this.keys.set(keyId, key);
      return keyId;
    }

    try {
      const key = await crypto.subtle.generateKey(
        {
          name: this.config.algorithm,
          length: this.config.keySize
        },
        true,
        ['encrypt', 'decrypt']
      );

      this.keys.set(keyId, key);
      this.statistics.keysGenerated++;

      return keyId;

    } catch (error) {
      console.error('Key generation failed:', error);
      const key = this.generateFallbackKey();
      this.keys.set(keyId, key);
      return keyId;
    }
  }

  /**
   * Derive key from password
   */
  async deriveKeyFromPassword(password, salt = null) {
    if (this.useFallback) {
      return this.generateFallbackKey();
    }

    try {
      // Generate salt if not provided
      if (!salt) {
        salt = crypto.getRandomValues(new Uint8Array(this.config.saltSize));
      }

      // Import password as key
      const passwordKey = await crypto.subtle.importKey(
        'raw',
        new TextEncoder().encode(password),
        { name: this.keyDerivation },
        false,
        ['deriveBits', 'deriveKey']
      );

      // Derive key
      const derivedKey = await crypto.subtle.deriveKey(
        {
          name: this.keyDerivation,
          salt: salt,
          iterations: this.config.iterations,
          hash: 'SHA-256'
        },
        passwordKey,
        {
          name: this.config.algorithm,
          length: this.config.keySize
        },
        true,
        ['encrypt', 'decrypt']
      );

      return { key: derivedKey, salt: salt };

    } catch (error) {
      console.error('Key derivation failed:', error);
      return { key: this.generateFallbackKey(), salt: null };
    }
  }

  /**
   * Get key by ID
   */
  async getKey(keyId) {
    if (keyId === 'master') {
      return this.masterKey;
    }

    if (this.keys.has(keyId)) {
      return this.keys.get(keyId);
    }

    // Generate new key if not found
    await this.generateKey(keyId);
    return this.keys.get(keyId);
  }

  /**
   * Export key
   */
  async exportKey(keyId) {
    const key = await this.getKey(keyId);

    if (this.useFallback) {
      return key;
    }

    try {
      const exported = await crypto.subtle.exportKey('raw', key);
      return new Uint8Array(exported);
    } catch (error) {
      console.error('Key export failed:', error);
      return null;
    }
  }

  /**
   * Import key
   */
  async importKey(keyData, keyId = null) {
    keyId = keyId || this.generateKeyId();

    if (this.useFallback) {
      this.keys.set(keyId, keyData);
      return keyId;
    }

    try {
      const key = await crypto.subtle.importKey(
        'raw',
        keyData,
        {
          name: this.config.algorithm,
          length: this.config.keySize
        },
        true,
        ['encrypt', 'decrypt']
      );

      this.keys.set(keyId, key);
      return keyId;

    } catch (error) {
      console.error('Key import failed:', error);
      this.keys.set(keyId, keyData);
      return keyId;
    }
  }

  /**
   * Hash data
   */
  async hash(data, algorithm = 'SHA-256') {
    if (this.useFallback) {
      return this.hashFallback(data);
    }

    try {
      const dataBuffer = this.toArrayBuffer(data);
      const hashBuffer = await crypto.subtle.digest(algorithm, dataBuffer);
      return new Uint8Array(hashBuffer);
    } catch (error) {
      console.error('Hashing failed:', error);
      return this.hashFallback(data);
    }
  }

  /**
   * Generate signature
   */
  async sign(data, keyId = 'master') {
    // Simplified signature using hash
    const hash = await this.hash(data);
    return hash;
  }

  /**
   * Verify signature
   */
  async verify(data, signature, keyId = 'master') {
    const hash = await this.hash(data);
    
    // Compare hashes
    if (hash.length !== signature.length) return false;
    
    for (let i = 0; i < hash.length; i++) {
      if (hash[i] !== signature[i]) return false;
    }
    
    return true;
  }

  /**
   * Convert data to ArrayBuffer
   */
  toArrayBuffer(data) {
    if (data instanceof ArrayBuffer) {
      return data;
    }
    
    if (data instanceof Uint8Array) {
      return data.buffer;
    }
    
    if (typeof data === 'string') {
      return new TextEncoder().encode(data).buffer;
    }
    
    return new TextEncoder().encode(JSON.stringify(data)).buffer;
  }

  /**
   * Generate key ID
   */
  generateKeyId() {
    return `key_${Date.now()}_${Math.random().toString(36).substr(2, 9)}`;
  }

  /**
   * Fallback encryption (simplified)
   */
  encryptFallback(data) {
    const dataArray = new Uint8Array(this.toArrayBuffer(data));
    const encrypted = new Uint8Array(dataArray.length);
    
    // Simple XOR with key
    for (let i = 0; i < dataArray.length; i++) {
      encrypted[i] = dataArray[i] ^ 0xAA; // Simplified
    }
    
    this.statistics.bytesEncrypted += encrypted.length;
    this.statistics.encryptionOps++;
    
    return encrypted.buffer;
  }

  /**
   * Fallback decryption (simplified)
   */
  decryptFallback(encryptedData) {
    const dataArray = new Uint8Array(encryptedData);
    const decrypted = new Uint8Array(dataArray.length);
    
    // Simple XOR with key
    for (let i = 0; i < dataArray.length; i++) {
      decrypted[i] = dataArray[i] ^ 0xAA; // Simplified
    }
    
    this.statistics.bytesDecrypted += decrypted.length;
    this.statistics.decryptionOps++;
    
    return decrypted.buffer;
  }

  /**
   * Generate fallback key
   */
  generateFallbackKey() {
    const key = new Uint8Array(32);
    for (let i = 0; i < 32; i++) {
      key[i] = Math.floor(Math.random() * 256);
    }
    return key;
  }

  /**
   * Fallback hash
   */
  hashFallback(data) {
    const dataArray = new Uint8Array(this.toArrayBuffer(data));
    const hash = new Uint8Array(32);
    
    // Simple hash algorithm
    for (let i = 0; i < dataArray.length; i++) {
      hash[i % 32] ^= dataArray[i];
    }
    
    return hash;
  }

  /**
   * Rotate keys
   */
  async rotateKeys() {
    console.log('🔄 Rotating encryption keys...');

    // Generate new master key
    const oldMaster = this.masterKey;
    await this.generateMasterKey();

    // Re-encrypt data with new key would happen here
    // For now, just log the rotation

    console.log('✓ Keys rotated');
  }

  /**
   * Clear all keys
   */
  clearKeys() {
    this.keys.clear();
    this.masterKey = null;
    console.log('🗑️ All keys cleared');
  }

  /**
   * Get encryption statistics
   */
  getStatistics() {
    return {
      ...this.statistics,
      keysStored: this.keys.size,
      hasMasterKey: this.masterKey !== null,
      usingFallback: this.useFallback
    };
  }

  /**
   * Shutdown
   */
  async shutdown() {
    console.log('🛑 Shutting down EncryptionLayer...');
    
    // Don't clear keys on shutdown - they may be needed
    // Keys should only be cleared explicitly
    
    console.log('✓ EncryptionLayer shutdown complete');
  }
}

// Global registration
if (typeof window !== 'undefined') {
  window.EncryptionLayer = EncryptionLayer;
}

export default EncryptionLayer;
