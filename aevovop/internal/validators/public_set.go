package validators

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/aevov/aevovop/internal/validatorstore"
	"github.com/aevov/aevovop/internal/walletstore"
	"github.com/pocketbase/pocketbase/daos"
	"github.com/pocketbase/pocketbase/models"
)

// The public validator set is what one machine hands another so both compute the
// same eligible set and therefore the same producer schedule. It carries public
// material only — the validator id, the public key, the wallet address, the
// network registry standing the eligibility rule reads, and the active stake
// rows. No private key travels in it: the voting key stays in the keystore
// directory of the machine that registered the validator, so a machine that
// imports a set can name the producers for every height but casts and produces
// only for the validators whose keys it holds itself.

// PublicStakeRow is one active stake a validator holds on the machine that
// exported the set. Eligibility reads the stake weight from these rows, so a
// machine that imports a validator without its stakes computes a different
// eligible set than the source did.
type PublicStakeRow struct {
	StakeID       string    `json:"stake_id"`
	NodeID        string    `json:"node_id"`
	WalletAddress string    `json:"wallet_address"`
	Amount        int64     `json:"amount"`
	Currency      string    `json:"currency"`
	StartedAt     time.Time `json:"started_at"`
	LockedUntil   time.Time `json:"locked_until"`
}

// PublicValidatorRow is one eligible validator as another machine reads it.
type PublicValidatorRow struct {
	ValidatorID   string           `json:"validator_id"`
	PublicKey     string           `json:"public_key"`
	WalletAddress string           `json:"wallet_address"`
	NodeID        string           `json:"node_id"`
	Endpoint      string           `json:"endpoint,omitempty"`
	Reputation    float64          `json:"reputation"`
	Status        string           `json:"status"`
	Stakes        []PublicStakeRow `json:"stakes,omitempty"`
}

// PublicValidatorSet is an exported eligible set. The validators are in the
// order Registry.Eligible returns them, which is validator id ascending, and the
// import writes them in that order.
type PublicValidatorSet struct {
	ExportedAt     time.Time            `json:"exported_at"`
	ValidatorCount int                  `json:"validator_count"`
	Validators     []PublicValidatorRow `json:"validators"`
}

// ImportOutcome counts what one import wrote. Imported and Unchanged are the
// validator rows; StandingsCreated and StandingsUpdated are the network registry
// rows; StakesWritten and StakesSkipped are the stake rows. A skipped stake is
// one whose stake id this machine already holds: the local row is this machine's
// record of a stake it made, and an import does not rewrite a financial record
// it did not create.
type ImportOutcome struct {
	Imported         int `json:"imported"`
	Unchanged        int `json:"unchanged"`
	StandingsCreated int `json:"standings_created"`
	StandingsUpdated int `json:"standings_updated"`
	StakesWritten    int `json:"stakes_written"`
	StakesSkipped    int `json:"stakes_skipped"`
}

// nodeStatuses are the status values the network registry collection accepts,
// published by migrations/1700000000_initial_collections.go. A payload carrying
// anything else is refused before the write, because the collection's select
// check would refuse it mid-transaction with a message that does not name the
// validator.
var nodeStatuses = map[string]bool{
	"online":      true,
	"offline":     true,
	"suspended":   true,
	"maintenance": true,
}

// ExportPublic returns this machine's eligible validators as the rows another
// machine imports. Only eligible validators travel: the set that decides the
// producer schedule is the eligible one, and carrying a validator this machine
// would not vote for would invite the target to compute a set this machine does
// not hold.
func (r *Registry) ExportPublic(ctx context.Context) (PublicValidatorSet, error) {
	eligible, err := r.Eligible(ctx)
	if err != nil {
		return PublicValidatorSet{}, err
	}

	rows := make([]PublicValidatorRow, 0, len(eligible))
	for _, v := range eligible {
		standing := r.readNodeStanding(ctx, v.NodeID)
		if !standing.registered {
			return PublicValidatorSet{}, fmt.Errorf("validator %s is eligible with no network registry row to export", v.ID)
		}
		stakes, err := r.activeStakes(ctx, v.WalletAddress)
		if err != nil {
			return PublicValidatorSet{}, err
		}
		rows = append(rows, PublicValidatorRow{
			ValidatorID:   v.ID,
			PublicKey:     v.PublicKey,
			WalletAddress: v.WalletAddress,
			NodeID:        v.NodeID,
			Endpoint:      standing.endpoint,
			Reputation:    standing.reputation,
			Status:        standing.status,
			Stakes:        stakes,
		})
	}

	return PublicValidatorSet{
		ExportedAt:     time.Now().UTC(),
		ValidatorCount: len(rows),
		Validators:     rows,
	}, nil
}

// ImportPublic writes another machine's eligible set onto this machine: one
// validator_keys row, one network registry standing row and the active stake rows
// per validator. Every row is re-checked against the derivations Create enforces,
// so a payload cannot write a validator id or a wallet address the public key
// does not derive and eligibility would then read differently.
//
// The standing row is written with the source's reputation and status over this
// machine's own. The producer schedule orders by reputation, so two machines
// holding different scores for the same validator name different producers for
// the same height; matching the source is what makes the schedules agree.
//
// The write runs in one transaction: a payload that fails half way through leaves
// no rows behind, and re-running the import after fixing it starts from the state
// the machine was in.
func (r *Registry) ImportPublic(ctx context.Context, set PublicValidatorSet) (ImportOutcome, error) {
	if err := validatePublicSet(set); err != nil {
		return ImportOutcome{}, err
	}

	outcome := ImportOutcome{}
	err := r.app.Dao().RunInTransaction(func(txDao *daos.Dao) error {
		keysCollection, err := txDao.FindCollectionByNameOrId(KeysCollection)
		if err != nil {
			return fmt.Errorf("validator_keys collection missing: %w", err)
		}
		nodesCollection, err := txDao.FindCollectionByNameOrId(NodesCollection)
		if err != nil {
			return fmt.Errorf("network registry collection missing: %w", err)
		}
		stakesCollection, err := txDao.FindCollectionByNameOrId(StakesCollection)
		if err != nil {
			return fmt.Errorf("stakes collection missing: %w", err)
		}

		for _, row := range set.Validators {
			if err := writePublicValidator(txDao, keysCollection, nodesCollection, stakesCollection, row, &outcome); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return ImportOutcome{}, err
	}
	return outcome, nil
}

// writePublicValidator writes one payload row: the validator row, its standing
// row and its stake rows. It runs inside the import transaction, so an error here
// rolls back every row the import wrote.
func writePublicValidator(txDao *daos.Dao, keysCollection, nodesCollection, stakesCollection *models.Collection,
	row PublicValidatorRow, outcome *ImportOutcome) error {

	existing, found, err := findFirstRecord(txDao, KeysCollection, "validator_id = {:id}",
		map[string]interface{}{"id": row.ValidatorID})
	if err != nil {
		return fmt.Errorf("reading validator %s: %w", row.ValidatorID, err)
	}

	if found {
		if existing.GetString("public_key") != row.PublicKey ||
			existing.GetString("wallet_address") != row.WalletAddress {
			return fmt.Errorf("validator %s is already registered with different public material: the import refuses to overwrite a validator this machine registered", row.ValidatorID)
		}
		if existing.GetString("node_id") != row.NodeID {
			return fmt.Errorf("validator %s is registered under node %q and the payload names node %q: the eligibility rule reads the node id from this row, so the two must agree",
				row.ValidatorID, existing.GetString("node_id"), row.NodeID)
		}
		outcome.Unchanged++
	} else {
		byKey, found, err := findFirstRecord(txDao, KeysCollection, "public_key = {:key}",
			map[string]interface{}{"key": row.PublicKey})
		if err != nil {
			return fmt.Errorf("reading public key %s: %w", row.PublicKey, err)
		}
		if found {
			return fmt.Errorf("public key %s is already registered as validator %s", row.PublicKey, byKey.GetString("validator_id"))
		}

		record := models.NewRecord(keysCollection)
		record.Set("validator_id", row.ValidatorID)
		record.Set("public_key", row.PublicKey)
		record.Set("wallet_address", row.WalletAddress)
		record.Set("node_id", row.NodeID)
		record.Set("created_at", time.Now().UTC())
		if err := txDao.SaveRecord(record); err != nil {
			return fmt.Errorf("storing validator %s: %w", row.ValidatorID, err)
		}
		outcome.Imported++
	}

	standing, found, err := findFirstRecord(txDao, NodesCollection, "node_id = {:id}",
		map[string]interface{}{"id": row.NodeID})
	if err != nil {
		return fmt.Errorf("reading the network registry row for %s: %w", row.ValidatorID, err)
	}
	if found {
		standing.Set("public_key", row.PublicKey)
		standing.Set("reputation_score", row.Reputation)
		standing.Set("status", row.Status)
		if row.Endpoint != "" {
			standing.Set("endpoint", row.Endpoint)
		}
		if err := txDao.SaveRecord(standing); err != nil {
			return fmt.Errorf("writing the network registry row for %s: %w", row.ValidatorID, err)
		}
		outcome.StandingsUpdated++
	} else {
		record := models.NewRecord(nodesCollection)
		capabilities, err := json.Marshal([]string{"block_vote"})
		if err != nil {
			return fmt.Errorf("encoding validator capabilities: %w", err)
		}
		metadata, err := json.Marshal(map[string]string{"validator_id": row.ValidatorID})
		if err != nil {
			return fmt.Errorf("encoding validator metadata: %w", err)
		}
		record.Set("node_id", row.NodeID)
		record.Set("node_type", "validator")
		record.Set("public_key", row.PublicKey)
		record.Set("endpoint", row.Endpoint)
		record.Set("capabilities", string(capabilities))
		record.Set("metadata", string(metadata))
		record.Set("reputation_score", row.Reputation)
		record.Set("total_validations", 0)
		record.Set("successful_validations", 0)
		record.Set("rewards_earned", 0)
		record.Set("status", row.Status)
		record.Set("last_heartbeat", time.Now())
		if err := txDao.SaveRecord(record); err != nil {
			return fmt.Errorf("writing the network registry row for %s: %w", row.ValidatorID, err)
		}
		outcome.StandingsCreated++
	}

	for _, stake := range row.Stakes {
		_, found, err := findFirstRecord(txDao, StakesCollection, "stake_id = {:id}",
			map[string]interface{}{"id": stake.StakeID})
		if err != nil {
			return fmt.Errorf("reading stake %s: %w", stake.StakeID, err)
		}
		if found {
			outcome.StakesSkipped++
			continue
		}

		record := models.NewRecord(stakesCollection)
		record.Set("stake_id", stake.StakeID)
		record.Set("node_id", stake.NodeID)
		record.Set("wallet_address", stake.WalletAddress)
		record.Set("amount", stake.Amount)
		record.Set("currency", stake.Currency)
		record.Set("started_at", stake.StartedAt.UTC().Format(time.RFC3339))
		record.Set("locked_until", stake.LockedUntil.UTC().Format(time.RFC3339))
		record.Set("slashed", false)
		if err := txDao.SaveRecord(record); err != nil {
			return fmt.Errorf("storing stake %s for %s: %w", stake.StakeID, row.ValidatorID, err)
		}
		outcome.StakesWritten++
	}
	return nil
}

// validatePublicSet refuses a payload this machine could not read the same way
// the source read it. The checks are the derivations Create applies plus the
// column bounds and select values the collections publish, so a refused payload
// fails here with the validator named rather than inside the transaction.
func validatePublicSet(set PublicValidatorSet) error {
	if len(set.Validators) == 0 {
		return errors.New("the imported set holds no validators")
	}

	seen := make(map[string]bool, len(set.Validators))
	for _, row := range set.Validators {
		if row.ValidatorID == "" || row.PublicKey == "" || row.WalletAddress == "" || row.NodeID == "" {
			return fmt.Errorf("validator row %q: the validator id, public key, wallet address and node id are all required", row.ValidatorID)
		}
		if seen[row.ValidatorID] {
			return fmt.Errorf("validator %s is listed twice in the imported set", row.ValidatorID)
		}
		seen[row.ValidatorID] = true

		if want := validatorstore.ValidatorID(row.PublicKey); want != row.ValidatorID {
			return fmt.Errorf("validator id %s does not derive from public key %s (want %s)", row.ValidatorID, row.PublicKey, want)
		}
		if want := walletstore.DeriveAddress(row.PublicKey); want != row.WalletAddress {
			return fmt.Errorf("wallet address %s does not derive from public key %s (want %s)", row.WalletAddress, row.PublicKey, want)
		}
		if row.Reputation < 0 || row.Reputation > 100 {
			return fmt.Errorf("validator %s: reputation %g is outside the 0 to 100 range the network registry column holds", row.ValidatorID, row.Reputation)
		}
		if !nodeStatuses[row.Status] {
			return fmt.Errorf("validator %s: status %q is not one of the network registry values", row.ValidatorID, row.Status)
		}

		stakes := make(map[string]bool, len(row.Stakes))
		for _, stake := range row.Stakes {
			if stake.StakeID == "" {
				return fmt.Errorf("validator %s: a stake row carries no stake id", row.ValidatorID)
			}
			if stakes[stake.StakeID] {
				return fmt.Errorf("validator %s: stake %s is listed twice", row.ValidatorID, stake.StakeID)
			}
			stakes[stake.StakeID] = true
			if stake.WalletAddress != row.WalletAddress {
				return fmt.Errorf("validator %s: stake %s is held by wallet %s, not %s, so the stake weight would not read it",
					row.ValidatorID, stake.StakeID, stake.WalletAddress, row.WalletAddress)
			}
			if stake.Amount <= 0 {
				return fmt.Errorf("validator %s: stake %s holds %d base units", row.ValidatorID, stake.StakeID, stake.Amount)
			}
			if stake.Currency == "" {
				return fmt.Errorf("validator %s: stake %s carries no currency", row.ValidatorID, stake.StakeID)
			}
			if stake.StartedAt.IsZero() || stake.LockedUntil.IsZero() {
				return fmt.Errorf("validator %s: stake %s carries no start or lock date", row.ValidatorID, stake.StakeID)
			}
		}
	}
	return nil
}

// findFirstRecord reads one record by filter and reports whether a row exists. A
// missing row is not an error on this path: the import reads it to choose between
// writing a new row and leaving one already present.
func findFirstRecord(dao *daos.Dao, collection, filter string, params map[string]interface{}) (*models.Record, bool, error) {
	record, err := dao.FindFirstRecordByFilter(collection, filter, params)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return record, true, nil
}
