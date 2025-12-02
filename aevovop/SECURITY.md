# Security Policy

## 🔒 Security Features

AevovOP includes a comprehensive security system inspired by Ghost, providing enterprise-grade runtime threat detection and response capabilities.

### Built-in Security Capabilities

- **Runtime Threat Detection**: 10 detection types including memory anomalies, code injection, and API hooks
- **Process Monitoring**: Deep analysis of running processes with threat scoring
- **Network Security**: C2 detection, suspicious connection blocking, IP filtering
- **File Integrity Monitoring**: SHA-256 baseline verification with real-time change detection
- **Auto-Quarantine**: Policy-based automatic threat isolation
- **MITRE ATT&CK Mapping**: Industry-standard threat categorization
- **Byzantine Consensus**: Distributed threat validation across network nodes

### Security Endpoints

- `POST /api/aevovop/security/scan` - System-wide security scan
- `GET /api/aevovop/security/detections` - List all detected threats
- `POST /api/aevovop/security/detections/:id/resolve` - Resolve threats
- `GET /api/aevovop/security/quarantine` - Manage quarantined items

See [API_REFERENCE.md](API_REFERENCE.md) for complete security API documentation.

---

## 🐛 Reporting a Vulnerability

We take security vulnerabilities seriously. If you discover a security issue, please follow responsible disclosure practices.

### How to Report

**DO NOT** open a public GitHub issue for security vulnerabilities.

Instead, please report security issues via:

1. **Email**: security@aevov.io (preferred)
2. **GitHub Security Advisories**: [Create a private security advisory](../../security/advisories/new)

### What to Include

Please include as much information as possible:

- **Type of vulnerability** (e.g., injection, authentication bypass, privilege escalation)
- **Affected component** (e.g., API endpoint, module, function)
- **Steps to reproduce** (detailed instructions)
- **Proof of concept** (if available)
- **Impact assessment** (what can an attacker do?)
- **Suggested fix** (if you have one)

### Response Timeline

- **Initial response**: Within 48 hours
- **Status update**: Within 5 business days
- **Fix timeline**: Depends on severity
  - Critical: 7 days
  - High: 14 days
  - Medium: 30 days
  - Low: 60 days

### Security Updates

- Security patches will be released as soon as possible
- Security advisories will be published on GitHub
- Users will be notified via release notes
- Critical vulnerabilities will trigger immediate notification

---

## 🛡️ Supported Versions

| Version | Supported          |
| ------- | ------------------ |
| 2.0.x   | ✅ Yes             |
| 1.x.x   | ❌ No (archived)   |

Only the latest major version receives security updates.

---

## 🔐 Security Best Practices

### Deployment Security

1. **Use HTTPS/TLS**
   - Always deploy behind a reverse proxy with SSL/TLS
   - Never expose the application directly to the internet
   - Use strong TLS configuration (TLS 1.3+)

2. **Authentication & Authorization**
   - Enable PocketBase authentication for all endpoints
   - Use API keys for service-to-service communication
   - Implement rate limiting to prevent abuse
   - Regularly rotate API keys and secrets

3. **Network Security**
   - Bind to localhost only: `--http=127.0.0.1:8090`
   - Use firewall rules to restrict access
   - Enable security scanning: `POST /api/aevovop/security/scan`
   - Monitor network connections for suspicious activity

4. **Database Security**
   - Set `POCKETBASE_ENCRYPTION_KEY` environment variable
   - Regular backups of `pb_data/` directory
   - Use database encryption at rest
   - Restrict file permissions: `chmod 600 pb_data/data.db`

5. **Environment Variables**
   ```bash
   # Never commit these to version control
   export POCKETBASE_ENCRYPTION_KEY="your-32-byte-secret-key"
   export AWS_ACCESS_KEY_ID="your-aws-key"
   export AWS_SECRET_ACCESS_KEY="your-aws-secret"
   ```

6. **Regular Updates**
   - Keep AevovOP updated to the latest version
   - Monitor GitHub releases for security patches
   - Subscribe to security advisories
   - Run security scans regularly

### Production Hardening

```bash
# 1. Run with minimal privileges
sudo -u aevovop ./aevovop serve

# 2. Use systemd with security hardening
[Service]
NoNewPrivileges=yes
PrivateTmp=yes
ProtectSystem=strict
ProtectHome=yes
ReadWritePaths=/var/lib/aevovop

# 3. Enable security monitoring
curl -X POST http://localhost:8090/api/aevovop/security/scan

# 4. Configure file integrity monitoring
# Add critical paths to security policy
curl -X POST http://localhost:8090/api/aevovop/security/policy \
  -d '{"watched_paths": ["/etc", "/usr/bin", "/app"]}'
```

### Docker Security

```dockerfile
# Use minimal base image
FROM alpine:latest

# Run as non-root user
RUN adduser -D -u 1000 aevovop
USER aevovop

# Drop capabilities
docker run --cap-drop=ALL --cap-add=NET_BIND_SERVICE aevovop
```

---

## 📊 Security Audit History

| Date | Auditor | Scope | Findings | Status |
|------|---------|-------|----------|--------|
| 2025-12-02 | Internal | Full codebase | 0 critical, 0 high | ✅ Clean |

---

## 🔍 Known Security Considerations

### Current Limitations

1. **Userspace Security Only**
   - Cannot detect kernel-level attacks without eBPF/driver
   - Rootkits may evade detection
   - Recommendation: Use in combination with kernel-level security

2. **False Positives Possible**
   - Legitimate software may trigger detections (debuggers, JIT compilers)
   - Recommendation: Use allowlists for known-good software

3. **Linux-Focused**
   - Full security features optimized for Linux
   - macOS/Windows support is basic (uses `ps` fallback)
   - Recommendation: Deploy on Linux for production

### Mitigations

All known limitations are documented and mitigated through:
- Configurable security policies
- Allowlist/blocklist management
- Threat level thresholds
- Manual review workflows

---

## 🏆 Security Recognition

We appreciate security researchers who help improve AevovOP. Researchers who report valid vulnerabilities will be:

- Credited in release notes (unless they prefer anonymity)
- Listed in ACKNOWLEDGMENTS.md
- Eligible for swag/rewards (for significant findings)

---

## 📚 Security Resources

- [MITRE ATT&CK Framework](https://attack.mitre.org/)
- [OWASP Top 10](https://owasp.org/www-project-top-ten/)
- [CWE Top 25](https://cwe.mitre.org/top25/)
- [PocketBase Security](https://pocketbase.io/docs/security/)

---

## 📧 Contact

- **Security Email**: security@aevov.io
- **General Issues**: [GitHub Issues](../../issues)
- **Discussions**: [GitHub Discussions](../../discussions)

---

**Last Updated**: December 2, 2025

Thank you for helping keep AevovOP secure! 🔒
