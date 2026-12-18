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

// ValidatorSetHandlers serves the public validator-set transfer: the export an
// operator copies to another machine and the import that machine runs. Neither
// endpoint needs a keystore, so both are registered on a node that does not vote:
// a machine can hold the set before it holds a key, and the set is what decides
// who produces each height.
type ValidatorSetHandlers struct {
	registry *validators.Registry
}

// NewValidatorSetHandlers builds the transfer handlers over one app.
func NewValidatorSetHandlers(app *pocketbase.PocketBase) *ValidatorSetHandlers {
	return &ValidatorSetHandlers{registry: validators.NewRegistry(app)}
}

// Export returns this machine's eligible validators as public rows. The body is
// the payload an operator posts to another machine's import endpoint. It carries
// no private material of any kind.
func (h *ValidatorSetHandlers) Export(c echo.Context) error {
	set, err := h.registry.ExportPublic(c.Request().Context())
	if err != nil {
		return internalError("reading the eligible validator set", err)
	}
	return c.JSON(http.StatusOK, set)
}

// Import writes another machine's eligible validator set onto this machine. The
// response counts the rows written and names the validators the payload carried
// next to the ones this machine now admits, so a payload that imported but did
// not make a validator eligible is visible here rather than as a schedule that
// disagrees with a peer's.
func (h *ValidatorSetHandlers) Import(c echo.Context) error {
	var req validators.PublicValidatorSet
	if err := c.Bind(&req); err != nil {
		return apis.NewBadRequestError("invalid request", err)
	}
	ctx := c.Request().Context()

	outcome, err := h.registry.ImportPublic(ctx, req)
	if err != nil {
		return apis.NewBadRequestError("importing the validator set", err)
	}

	eligible, err := h.registry.Eligible(ctx)
	if err != nil {
		return internalError("reading back the eligible validator set", err)
	}
	ids := make([]string, 0, len(eligible))
	for _, v := range eligible {
		ids = append(ids, v.ID)
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"imported":               outcome.Imported,
		"unchanged":              outcome.Unchanged,
		"standings_created":      outcome.StandingsCreated,
		"standings_updated":      outcome.StandingsUpdated,
		"stakes_written":         outcome.StakesWritten,
		"stakes_skipped":         outcome.StakesSkipped,
		"payload_validator_ids":  rowIDs(req.Validators),
		"eligible_validator_ids": ids,
		"note":                   "an imported validator holds no voting key on this machine: the keystore for each is on the machine that registered it",
	})
}

// rowIDs returns the validator ids a payload carried, in payload order.
func rowIDs(rows []validators.PublicValidatorRow) []string {
	ids := make([]string, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ValidatorID)
	}
	return ids
}
