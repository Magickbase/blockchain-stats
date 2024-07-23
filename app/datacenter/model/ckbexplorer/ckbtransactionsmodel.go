package ckbexplorer

import (
	"database/sql"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ CkbTransactionsModel = (*customCkbTransactionsModel)(nil)

type CkbTransactions struct {
	Id        int64          `db:"id"`
	BlockHash sql.NullString `db:"block_hash"`
	Number    sql.NullInt64  `db:"number"`
	Timestamp sql.NullInt64  `db:"timestamp"`
}

type (
	CkbTransactionsModel interface {
	}

	customCkbTransactionsModel struct {
		*defaultCkbTransactionsModel
	}

	defaultCkbTransactionsModel struct {
		conn  sqlx.SqlConn
		table string
	}
)

func NewCkbTransactionsModel(conn sqlx.SqlConn) CkbTransactionsModel {
	return &customCkbTransactionsModel{
		defaultCkbTransactionsModel: newCkbTransactionsModel(conn),
	}
}

func newCkbTransactionsModel(conn sqlx.SqlConn) *defaultCkbTransactionsModel {
	return &defaultCkbTransactionsModel{
		conn:  conn,
		table: `"public"."ckb_transactions"`,
	}
}
