package handlers

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"

	"github.com/aevov/aevovop/internal/rewards"
	"github.com/aevov/aevovop/internal/walletstore"
	"github.com/labstack/echo/v5"
	"github.com/pocketbase/pocketbase/apis"
)

// These endpoints back the web wallet UI. The wallet key is held by the local
// node (server-side custody): the browser never sees a secret key except
// through the explicit backup download, and the node signs sends itself. This
// keeps BIP-340 signing in Go, consistent with the AevQoin security split, and
// needs no browser-side signing library.
//
// This custody model and the dev-fund endpoint are local-prototype features.
// A real deployment replaces server-side custody with an external signer and
// the dev-fund endpoint with a faucet or emission-backed funding.

// custodialKeystorePath is where the node-held wallet key is persisted.
func (h *RewardsHandlers) custodialKeystorePath() string {
	if p := os.Getenv("AEVQOIN_CUSTODIAL_KEYSTORE"); p != "" {
		return p
	}
	return filepath.Join("pb_data", "aevqoin-custodial.json")
}

// GenerateCustodialWallet creates a fresh key pair, registers its address as a
// wallet on the node, persists the keystore, and returns the address with a
// base64 backup. It refuses to overwrite an existing keystore unless force=1.
func (h *RewardsHandlers) GenerateCustodialWallet(c echo.Context) error {
	var req struct {
		NodeID string `json:"node_id"`
	}
	_ = c.Bind(&req)
	nodeID := req.NodeID
	if nodeID == "" {
		nodeID = "custodial-ui"
	}

	path := h.custodialKeystorePath()
	if _, err := os.Stat(path); err == nil && c.QueryParam("force") != "1" {
		return apis.NewBadRequestError("a custodial wallet already exists; restore or use force=1 to replace it", nil)
	}

	ks, err := walletstore.Generate()
	if err != nil {
		return apis.NewBadRequestError("generate keystore", err)
	}
	if _, err := h.walletManager.CreateWallet(c.Request().Context(), nodeID, ks.PublicKey); err != nil {
		return apis.NewBadRequestError("register wallet", err)
	}
	if err := walletstore.Save(ks, path); err != nil {
		return apis.NewBadRequestError("persist keystore", err)
	}

	backup, err := json.Marshal(ks)
	if err != nil {
		return apis.NewBadRequestError("encode backup", err)
	}
	return c.JSON(http.StatusCreated, map[string]interface{}{
		"address":    ks.Address,
		"public_key": ks.PublicKey,
		"backup_b64": base64.StdEncoding.EncodeToString(backup),
	})
}

// RestoreCustodialWallet accepts a base64 keystore backup, validates it,
// registers its address and persists it as the node's custodial wallet.
func (h *RewardsHandlers) RestoreCustodialWallet(c echo.Context) error {
	var req struct {
		BackupB64 string `json:"backup_b64"`
		NodeID    string `json:"node_id"`
	}
	if err := c.Bind(&req); err != nil {
		return apis.NewBadRequestError("invalid request", err)
	}
	if req.BackupB64 == "" {
		return apis.NewBadRequestError("backup_b64 is required", nil)
	}
	data, err := base64.StdEncoding.DecodeString(req.BackupB64)
	if err != nil {
		return apis.NewBadRequestError("backup is not base64", err)
	}
	var ks walletstore.KeyStore
	if err := json.Unmarshal(data, &ks); err != nil {
		return apis.NewBadRequestError("backup is not a keystore", err)
	}
	if err := ks.Validate(); err != nil {
		return apis.NewBadRequestError("backup failed validation", err)
	}

	nodeID := req.NodeID
	if nodeID == "" {
		nodeID = "custodial-ui"
	}
	if _, err := h.walletManager.CreateWallet(c.Request().Context(), nodeID, ks.PublicKey); err != nil {
		return apis.NewBadRequestError("register wallet", err)
	}
	if err := walletstore.Save(&ks, h.custodialKeystorePath()); err != nil {
		return apis.NewBadRequestError("persist keystore", err)
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"address":    ks.Address,
		"public_key": ks.PublicKey,
	})
}

// GetCustodialWallet returns the node's custodial wallet address and public
// key, or 404 when no keystore is persisted.
func (h *RewardsHandlers) GetCustodialWallet(c echo.Context) error {
	ks, err := walletstore.Load(h.custodialKeystorePath())
	if err != nil {
		return apis.NewNotFoundError("no custodial wallet on this node", err)
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"address":    ks.Address,
		"public_key": ks.PublicKey,
	})
}

// BackupCustodialWallet returns the persisted keystore as a base64 download.
// This is the only path that exposes the secret key, and only on an explicit
// backup request.
func (h *RewardsHandlers) BackupCustodialWallet(c echo.Context) error {
	ks, err := walletstore.Load(h.custodialKeystorePath())
	if err != nil {
		return apis.NewNotFoundError("no custodial wallet on this node", err)
	}
	data, err := json.Marshal(ks)
	if err != nil {
		return apis.NewBadRequestError("encode backup", err)
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"address":    ks.Address,
		"backup_b64": base64.StdEncoding.EncodeToString(data),
	})
}

// DevFund credits a wallet balance for local testing. It mints base units
// outside the emission schedule and is labeled as such in the UI; a real
// deployment uses a faucet or emission-backed funding instead.
func (h *RewardsHandlers) DevFund(c echo.Context) error {
	var req struct {
		Address    string `json:"address"`
		AmountBase int64  `json:"amount_base"`
	}
	if err := c.Bind(&req); err != nil {
		return apis.NewBadRequestError("invalid request", err)
	}
	if req.Address == "" || req.AmountBase <= 0 {
		return apis.NewBadRequestError("address and a positive amount_base are required", nil)
	}
	if err := h.walletManager.UpdateBalance(c.Request().Context(), req.Address, req.AmountBase, false); err != nil {
		return apis.NewBadRequestError("fund wallet", err)
	}
	bal, err := h.walletManager.GetBalance(c.Request().Context(), req.Address)
	if err != nil {
		return apis.NewBadRequestError("read balance", err)
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"funded_base_units": req.AmountBase,
		"balance":           bal,
	})
}

// SendCustodial signs a transfer with the node-held custodial key and submits
// it through the same verified path the CLI uses: the sender key must derive
// to the sender address, the wallet must be registered, and the nonce must
// exceed the wallet's last nonce.
func (h *RewardsHandlers) SendCustodial(c echo.Context) error {
	var req struct {
		To         string `json:"to"`
		AmountBase int64  `json:"amount_base"`
	}
	if err := c.Bind(&req); err != nil {
		return apis.NewBadRequestError("invalid request", err)
	}
	if req.To == "" || req.AmountBase <= 0 {
		return apis.NewBadRequestError("to and a positive amount_base are required", nil)
	}

	ks, err := walletstore.Load(h.custodialKeystorePath())
	if err != nil {
		return apis.NewBadRequestError("no custodial wallet on this node; generate or restore one first", err)
	}
	key, err := ks.KeyPair()
	if err != nil {
		return apis.NewBadRequestError("custodial key", err)
	}
	signedReq, err := rewards.BuildSignedWalletTransfer(key, req.To, req.AmountBase, 0)
	if err != nil {
		return apis.NewBadRequestError("sign transfer", err)
	}
	tx, err := h.transactionManager.SubmitWalletTransfer(c.Request().Context(), signedReq)
	if err != nil {
		return apis.NewBadRequestError("rejected transfer", err)
	}
	return c.JSON(http.StatusOK, tx)
}