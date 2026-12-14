

package assets

import (
	"github.com/go-teal/teal/pkg/models"
	"github.com/go-teal/teal/pkg/configs"
	"github.com/go-teal/teal/pkg/processing"
)

const RAW_SQL_DDS_FACT_TRANSACTIONS = `
WITH source AS (
    SELECT
        lower(hex(SHA256(concat(t.tx_hash, t.currency, t.wallet_address, toString(t.tx_index))))) AS pk_id,
        toDecimal128(t.amount, 0) AS amount,
        t.tx_created_on AS tx_created_on,
        toDate32(t.tx_created_on) AS tx_date,
        formatDateTime(toDateTime(t.tx_created_on), '%Y-%m-%d %H:00:00') AS tx_hour,
        t.tx_hash AS tx_hash,
        lower(hex(SHA256(concat(t.wallet_address, t.currency)))) AS fk_address_id,
        t.tx_index AS tx_index
    FROM staging.transactions AS t
    INNER JOIN dds.dim_addresses AS a
        ON a.wallet_address = t.wallet_address
        AND a.currency = t.currency
)
SELECT
    pk_id,
    amount,
    tx_created_on,
    tx_date,
    tx_hour,
    tx_hash,
    fk_address_id,
    tx_index
FROM source
{% if IsIncremental() %}
WHERE tx_date > (SELECT coalesce(maxOrNull(tx_created_on), toDate32('1900-01-01')) FROM dds.fact_transactions)
{% endif %}
`


const SQL_DDS_FACT_TRANSACTIONS_CREATE_TABLE = `
create table dds.fact_transactions
as (WITH source AS (
    SELECT
        lower(hex(SHA256(concat(t.tx_hash, t.currency, t.wallet_address, toString(t.tx_index))))) AS pk_id,
        toDecimal128(t.amount, 0) AS amount,
        t.tx_created_on AS tx_created_on,
        toDate32(t.tx_created_on) AS tx_date,
        formatDateTime(toDateTime(t.tx_created_on), '%Y-%m-%d %H:00:00') AS tx_hour,
        t.tx_hash AS tx_hash,
        lower(hex(SHA256(concat(t.wallet_address, t.currency)))) AS fk_address_id,
        t.tx_index AS tx_index
    FROM staging.transactions AS t
    INNER JOIN dds.dim_addresses AS a
        ON a.wallet_address = t.wallet_address
        AND a.currency = t.currency
)
SELECT
    pk_id,
    amount,
    tx_created_on,
    tx_date,
    tx_hour,
    tx_hash,
    fk_address_id,
    tx_index
FROM source
{% if IsIncremental() %}
WHERE tx_date > (SELECT coalesce(maxOrNull(tx_created_on), toDate32('1900-01-01')) FROM dds.fact_transactions)
{% endif %});

`
const SQL_DDS_FACT_TRANSACTIONS_INSERT = `
insert into dds.fact_transactions ({{ ModelFields }}) (WITH source AS (
    SELECT
        lower(hex(SHA256(concat(t.tx_hash, t.currency, t.wallet_address, toString(t.tx_index))))) AS pk_id,
        toDecimal128(t.amount, 0) AS amount,
        t.tx_created_on AS tx_created_on,
        toDate32(t.tx_created_on) AS tx_date,
        formatDateTime(toDateTime(t.tx_created_on), '%Y-%m-%d %H:00:00') AS tx_hour,
        t.tx_hash AS tx_hash,
        lower(hex(SHA256(concat(t.wallet_address, t.currency)))) AS fk_address_id,
        t.tx_index AS tx_index
    FROM staging.transactions AS t
    INNER JOIN dds.dim_addresses AS a
        ON a.wallet_address = t.wallet_address
        AND a.currency = t.currency
)
SELECT
    pk_id,
    amount,
    tx_created_on,
    tx_date,
    tx_hour,
    tx_hash,
    fk_address_id,
    tx_index
FROM source
{% if IsIncremental() %}
WHERE tx_date > (SELECT coalesce(maxOrNull(tx_created_on), toDate32('1900-01-01')) FROM dds.fact_transactions)
{% endif %})
`
const SQL_DDS_FACT_TRANSACTIONS_DROP_TABLE = `
drop table dds.fact_transactions
`
const SQL_DDS_FACT_TRANSACTIONS_TRUNCATE = `
delete from dds.fact_transactions where true;
truncate table dds.fact_transactions;
`




var ddsFactTransactionsModelDescriptor = &models.SQLModelDescriptor{
	Name: 				"dds.fact_transactions",
	RawSQL: 			RAW_SQL_DDS_FACT_TRANSACTIONS,

	CreateTableSQL: 	SQL_DDS_FACT_TRANSACTIONS_CREATE_TABLE,
	InsertSQL: 			SQL_DDS_FACT_TRANSACTIONS_INSERT,
	DropTableSQL: 		SQL_DDS_FACT_TRANSACTIONS_DROP_TABLE,
	TruncateTableSQL: 	SQL_DDS_FACT_TRANSACTIONS_TRUNCATE,


	Upstreams: []string {

		"staging.transactions",

		"dds.dim_addresses",

	},
	Downstreams: []string {

		"mart.mart_wallet_report",

	},
	ModelProfile:  &configs.ModelProfile{
		Name: 				"fact_transactions",
		Description: 		``,
		Stage: 				"dds",
		Connection: 		"default",
		Materialization: 	"incremental",
		IsDataFramed: 		false,
		PersistInputs: 		false,
		Tests: []*configs.TestProfile {

			{
				Name: 			"dds.test_transactions",
			},

		},
	},
}

var ddsFactTransactionsAsset processing.Asset = processing.InitSQLModelAsset(ddsFactTransactionsModelDescriptor)
