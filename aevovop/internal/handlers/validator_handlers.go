package handlers

import (
	"errors"
	"net/http"

	"github.com/aevov/aevovop/internal/rewards"
	"github.com/aevov/aevovop/internal/validators"
	"github.com/aevov/aevovop/internal/validatorstore"
	"github.com/aevov/aevovop/internal/walletstore"
	"github.com/labstack/echo/v5"
	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/apis"
)

// ValidatorHandlers registers validator identities. One registration is one
// operation: it generates a BIP-340 key in this process, writes the 0600
// keystore file, writes the validator row, writes the paired network registry
// row that supplies reputation and status, and writes the wallet row a stake is
// made from. The response carries public material only — the secret stays in
// the keystore file and is never returned, logged or stored in the database.
type ValidatorHandlers struct {
	registry *validators.Registry
	keys     *validatorstore.Store
	wallets  *rewards.WalletManager
}

// NewValidatorHandlers builds the registration handlers over an app and the
// keystore directory this node votes from.
func NewValidatorHandlers(app *pocketbase.PocketBase, keys *validatorstore.Store) (*ValidatorHandlers, error) {
	if keys == nil {
		return nil, errors.New("validator keystore store is nil")
	}
	return &ValidatorHandlers{
		registry: validators.NewRegistry(app),
		keys:     keys,
		wallets:  rewards.NewWalletManager(app),
	}, nil
}

// Register generates one validator key and registers it. The body is optional;
// an endpoint field records where the validator is reachable.
func (h *ValidatorHandlers) Register(c echo.Context) error {
	var req struct {
		Endpoint string `json:"endpoint"`
	}
	if c.Request().ContentLength > 0 {
		if err := c.Bind(&req); err != nil {
			return apis.NewBadRequestError("invalid request", err)
		}
	}

	ctx := c.Request().Context()

	ks, err := walletstore.Generate()
	if err != nil {
		return internalError("generating the validator key", err)
	}
	validatorID := validatorstore.ValidatorID(ks.PublicKey)
	if err := h.keys.Save(validatorID, ks); err != nil {
		return internalError("storing the validator keystore", err)
	}

	v := validators.Validator{
		ID:            validatorID,
		PublicKey:     ks.PublicKey,
		WalletAddress: ks.Address,
		NodeID:        validatorID,
	}
	v, err = h.registry.Create(ctx, v)
	if err != nil {
		return apis.NewBadRequestError("registering the validator", err)
	}
	if err := h.registry.EnsureNetworkNode(ctx, v, req.Endpoint); err != nil {
		return internalError("writing the network registry row", err)
	}
	// The wallet row is what a stake is made from: StakingManager reads the
	// wallet by address and checks it belongs to the node.
	if _, err := h.wallets.CreateWallet(ctx, v.NodeID, v.PublicKey); err != nil {
		return internalError("creating the validator wallet", err)
	}

	registered, err := h.registry.List(ctx)
	if err != nil {
		return internalError("reading back the validator set", err)
	}
	for _, row := range registered {
		if row.ID != v.ID {
			continue
		}
		return c.JSON(http.StatusCreated, map[string]interface{}{
			"validator_id":      row.ID,
			"public_key":        row.PublicKey,
			"wallet_address":    row.WalletAddress,
			"node_id":           row.NodeID,
			"staked_base_units": row.StakedBaseUnits,
			"reputation":        row.Reputation,
			"online":            row.Online,
			"eligible":          row.Eligible,
			"reason":            row.Reason,
			"note":              "the voting key is in the node keystore directory; back it up from there",
		})
	}
	return internalError("validator registered but not readable", nil)
}
