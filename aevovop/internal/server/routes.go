package server

import (
	"log"

	"github.com/aevov/aevovop/internal/handlers"
	"github.com/aevov/aevovop/internal/p2p"
	"github.com/aevov/aevovop/internal/validators"
	"github.com/aevov/aevovop/internal/validatorstore"
	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/core"
)

func RegisterCustomRoutes(app *pocketbase.PocketBase, e *core.ServeEvent, chainNode *p2p.Node, validatorKeys *validatorstore.Store) error {
	// Initialize handlers
	patternHandlers := handlers.NewPatternHandlers(app)
	inferenceHandlers := handlers.NewInferenceHandlers(app)
	storageHandlers := handlers.NewStorageHandlers(app)
	consensusHandlers := handlers.NewConsensusHandlers(app)
	networkHandlers := handlers.NewNetworkHandlers(app)
	rewardsHandlers := handlers.NewRewardsHandlers(app)
	analyticsHandlers := handlers.NewAnalyticsHandlers(app)
	modelHandlers := handlers.NewModelHandlers(app)
	securityHandlers := handlers.NewSecurityHandlers(app)

	// Confirmed wallet transfers join the chain node's ledger inclusion
	// queue so blocks record the height that carried each transfer. A nil
	// node leaves the wallet API ledger-only.
	rewardsHandlers.SetInclusionSink(chainNode)

	// A restart replays persisted blocks but the inclusion queue is
	// in-memory, so any confirmed transfer without a block height is
	// re-queued here to join a block after the restart.
	rewardsHandlers.RequeueUnincludedTransfers(chainNode)

	// API group for custom AevovOP endpoints. The token gate is off while
	// AEVQOIN_API_TOKEN is unset; when set it guards the spend-capable
	// wallet, rewards and staking writes (see auth_middleware.go).
	api := e.Router.Group("/api/aevovop")
	api.Use(tokenGate())

	// Pattern endpoints
	api.POST("/patterns/extract", patternHandlers.Extract)
	api.POST("/patterns/validate", patternHandlers.Validate)
	api.POST("/patterns/compress", patternHandlers.Compress)
	api.GET("/patterns/search", patternHandlers.Search)

	// Inference endpoints
	api.POST("/inference/execute", inferenceHandlers.Execute)
	api.POST("/inference/stream", inferenceHandlers.Stream)
	api.GET("/inference/sessions/:id", inferenceHandlers.GetSession)
	api.GET("/inference/sessions/:id/reasoning", inferenceHandlers.GetReasoning)

	// Model endpoints
	api.POST("/models/compile", modelHandlers.Compile)
	api.POST("/models/evolve", modelHandlers.Evolve)
	api.GET("/models/:id/download", modelHandlers.Download)
	api.GET("/models/:id/metadata", modelHandlers.GetMetadata)

	// Consensus endpoints
	api.POST("/consensus/initiate", consensusHandlers.InitiateConsensus)
	api.GET("/consensus/rounds/:id", consensusHandlers.GetConsensusRound)
	api.POST("/consensus/vote", consensusHandlers.SubmitVote)

	// Storage endpoints
	api.POST("/storage/chunks/upload", storageHandlers.UploadChunk)
	api.GET("/storage/chunks/:id/download", storageHandlers.DownloadChunk)
	api.GET("/storage/chunks/:id/verify", storageHandlers.VerifyChunk)
	api.POST("/storage/sync", storageHandlers.SyncStorage)
	api.GET("/storage/stats", storageHandlers.GetStorageStats)
	api.GET("/storage/health", storageHandlers.HealthCheck)

	// Network endpoints
	api.POST("/network/nodes/register", networkHandlers.RegisterNode)
	api.POST("/network/nodes/heartbeat", networkHandlers.NodeHeartbeat)
	api.GET("/network/nodes", networkHandlers.ListNodes)
	api.GET("/network/health", networkHandlers.GetNetworkHealth)

	// Rewards endpoints
	api.POST("/rewards/calculate", rewardsHandlers.CalculateReward)
	api.POST("/rewards/distribute", rewardsHandlers.DistributeRewards)
	api.POST("/rewards/distribute/auto", rewardsHandlers.AutoDistributeRewards)
	api.GET("/rewards/history/:nodeID", rewardsHandlers.GetRewardHistory)

	// Wallet endpoints
	api.POST("/wallets/create", rewardsHandlers.CreateWallet)
	api.GET("/wallets/:address/balance", rewardsHandlers.GetBalance)
	api.POST("/wallets/transfer", rewardsHandlers.Transfer)
	api.POST("/wallets/transfer-signed", rewardsHandlers.TransferSigned)
	api.GET("/wallets/:address/transactions", rewardsHandlers.GetTransactionHistory)

	// Wallet UI endpoints: node-held custodial wallet, local dev funding and
	// a server-signed send. These back the web wallet page.
	api.POST("/wallets/custodial/generate", rewardsHandlers.GenerateCustodialWallet)
	api.POST("/wallets/custodial/restore", rewardsHandlers.RestoreCustodialWallet)
	api.GET("/wallets/custodial", rewardsHandlers.GetCustodialWallet)
	api.GET("/wallets/custodial/backup", rewardsHandlers.BackupCustodialWallet)
	api.POST("/wallets/dev/fund", rewardsHandlers.DevFund)
	api.POST("/wallets/send", rewardsHandlers.SendCustodial)

	// Transaction endpoints
	api.GET("/transactions/:id", rewardsHandlers.GetTransaction)

	// Staking endpoints
	api.POST("/stakes/create", rewardsHandlers.CreateStake)
	api.POST("/stakes/unstake", rewardsHandlers.Unstake)
	api.GET("/stakes/:id", rewardsHandlers.GetStake)
	api.GET("/stakes/node/:nodeID", rewardsHandlers.GetStakes)
	api.POST("/stakes/:id/slash", rewardsHandlers.SlashStake)

	// Validator endpoints: registering a validator generates its voting key on
	// this node and writes it to the keystore directory the caller holds. A nil
	// store disables registration rather than picking a directory of its own, so
	// a caller that does not vote cannot create keystore files by accident.
	if validatorKeys != nil {
		if validatorHandlers, err := handlers.NewValidatorHandlers(app, validatorKeys); err != nil {
			log.Printf("aevovop: validator registration unavailable: %v", err)
		} else {
			api.POST("/validators/register", validatorHandlers.Register)
		}
	}

	// Validator-set transfer endpoints: the export an operator copies to another
	// machine and the import that machine runs, so every machine holds the same
	// eligible set and names the same producer for every height. Neither writes a
	// keystore file, so both are registered whether or not this node votes. Both
	// sit under the /validators prefix the token gate already covers.
	setHandlers := handlers.NewValidatorSetHandlers(app)
	api.POST("/validators/import", setHandlers.Import)
	api.GET("/validators/export", setHandlers.Export)

	// Analytics endpoints
	api.GET("/analytics/metrics", analyticsHandlers.GetMetrics)
	api.GET("/analytics/dashboard", analyticsHandlers.GetDashboard)
	api.POST("/analytics/query", analyticsHandlers.QueryMetrics)
	api.GET("/analytics/nodes/:nodeID/metrics", analyticsHandlers.GetNodeMetrics)
	api.GET("/analytics/nodes/:nodeID/performance", analyticsHandlers.GetNodePerformance)
	api.GET("/analytics/trends", analyticsHandlers.GetSystemTrends)
	api.GET("/analytics/top-performers", analyticsHandlers.GetTopPerformers)
	api.POST("/analytics/compare", analyticsHandlers.GetComparison)
	api.GET("/analytics/time-series", analyticsHandlers.GetTimeSeries)
	api.POST("/analytics/record", analyticsHandlers.RecordMetric)
	api.GET("/analytics/health", analyticsHandlers.GetHealth)

	// Security endpoints
	api.POST("/security/scan", securityHandlers.ScanSystem)
	api.GET("/security/scans/:id", securityHandlers.GetScanResult)
	api.GET("/security/detections", securityHandlers.ListDetections)
	api.GET("/security/detections/:id", securityHandlers.GetDetection)
	api.POST("/security/detections/:id/resolve", securityHandlers.ResolveDetection)
	api.GET("/security/metrics", securityHandlers.GetSecurityMetrics)
	api.GET("/security/quarantine", securityHandlers.GetQuarantineItems)
	api.POST("/security/quarantine/:id/restore", securityHandlers.RestoreQuarantineItem)
	api.DELETE("/security/quarantine/:id", securityHandlers.DeleteQuarantineItem)
	api.GET("/security/policy/:id", securityHandlers.GetSecurityPolicy)
	api.POST("/security/policy", securityHandlers.UpdateSecurityPolicy)
	api.POST("/security/scan/process/:pid", securityHandlers.ScanProcess)

	return nil
}

// RegisterExplorerRoutes adds the block-explorer read API over a running node.
// The registry may be nil, which leaves the validator read reporting this node's
// own standing. It is separate from RegisterCustomRoutes so the wallet CLI test,
// which builds a node-free route table, is unaffected. main.go calls this after
// starting the ChainService.
func RegisterExplorerRoutes(e *core.ServeEvent, node *p2p.Node, registry *validators.Registry) error {
	chainHandlers := handlers.NewChainHandlers(node)
	chainHandlers.UseRegistry(registry)
	api := e.Router.Group("/api/aevovop")

	api.GET("/chain/tip", chainHandlers.Tip)
	api.GET("/chain/blocks", chainHandlers.Blocks)
	api.GET("/chain/blocks/:height", chainHandlers.BlockByHeight)
	api.GET("/chain/mempool", chainHandlers.Mempool)
	api.GET("/chain/validators", chainHandlers.Validators)
	api.GET("/chain/emission", chainHandlers.Emission)

	return nil
}
