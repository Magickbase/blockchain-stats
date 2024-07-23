package ckbexplorer

import (
	"database/sql"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ BlocksModel = (*customBlocksModel)(nil)

type Blocks struct {
	Id        int64          `db:"id"`
	BlockHash sql.NullString `db:"block_hash"`
	Number    sql.NullInt64  `db:"number"`
	Timestamp sql.NullInt64  `db:"timestamp"`
}

type (
	BlocksModel interface {
	}

	customBlocksModel struct {
		*defaultBlocksModel
	}

	defaultBlocksModel struct {
		conn  sqlx.SqlConn
		table string
	}
)

func NewBlocksModel(conn sqlx.SqlConn) BlocksModel {
	return &customBlocksModel{
		defaultBlocksModel: newBlocksModel(conn),
	}
}

func newBlocksModel(conn sqlx.SqlConn) *defaultBlocksModel {
	return &defaultBlocksModel{
		conn:  conn,
		table: `"public"."blocks"`,
	}
}
