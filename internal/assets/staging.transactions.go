

package assets

import (
	"github.com/go-teal/teal/pkg/models"
	"github.com/go-teal/teal/pkg/configs"
	"github.com/go-teal/teal/pkg/processing"
)

const RAW_SQL_STAGING_TRANSACTIONS = `
SELECT
    id,
    tx_created_on,
    tx_hash,
    currency,
    amount,
    wallet_address,
    tx_index,
    is_suspicious
FROM raw_source.transactions
`


const SQL_STAGING_TRANSACTIONS_CREATE_TABLE = `
create table staging.transactions
as (SELECT
    id,
    tx_created_on,
    tx_hash,
    currency,
    amount,
    wallet_address,
    tx_index,
    is_suspicious
FROM raw_source.transactions);

`
const SQL_STAGING_TRANSACTIONS_INSERT = `
insert into staging.transactions ({{ ModelFields }}) (SELECT
    id,
    tx_created_on,
    tx_hash,
    currency,
    amount,
    wallet_address,
    tx_index,
    is_suspicious
FROM raw_source.transactions)
`
const SQL_STAGING_TRANSACTIONS_DROP_TABLE = `
drop table staging.transactions
`
const SQL_STAGING_TRANSACTIONS_TRUNCATE = `
delete from staging.transactions where true;
truncate table staging.transactions;
`




var stagingTransactionsModelDescriptor = &models.SQLModelDescriptor{
	Name: 				"staging.transactions",
	RawSQL: 			RAW_SQL_STAGING_TRANSACTIONS,

	CreateTableSQL: 	SQL_STAGING_TRANSACTIONS_CREATE_TABLE,
	InsertSQL: 			SQL_STAGING_TRANSACTIONS_INSERT,
	DropTableSQL: 		SQL_STAGING_TRANSACTIONS_DROP_TABLE,
	TruncateTableSQL: 	SQL_STAGING_TRANSACTIONS_TRUNCATE,


	Upstreams: []string {

	},
	Downstreams: []string {

		"dds.fact_transactions",

	},
	ModelProfile:  &configs.ModelProfile{
		Name: 				"transactions",
		Description: 		``,
		Stage: 				"staging",
		Connection: 		"default",
		Materialization: 	"table",
		IsDataFramed: 		false,
		PersistInputs: 		false,
		Tests: []*configs.TestProfile {

		},
	},
}

var stagingTransactionsAsset processing.Asset = processing.InitSQLModelAsset(stagingTransactionsModelDescriptor)
