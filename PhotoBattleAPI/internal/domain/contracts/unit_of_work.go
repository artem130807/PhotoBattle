package contracts

import "context"

type UnitOfWork interface {
	Begin(ctx context.Context) (UnitOfWorkTx, error)
	Do(ctx context.Context, fn func(ctx context.Context, tx UnitOfWorkTx) error) error
}

type UnitOfWorkTx interface {
	Users() UserRepository
	Photos() PhotoUserRepository
	Battles() BattleRepository
	Wallets() UserWalletRepository
	Sessions() UserSessionRepository
	StarsDebits() StarsDebitRepository
	StarsWritings() StarsWritingRepository
	WalletTransactions() WalletTransactionRepository
	Events() EventStoreRepository

	Commit() error
	Rollback() error
}
