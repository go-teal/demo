

package assets

import (
	"github.com/go-teal/teal/pkg/models"
	"github.com/go-teal/teal/pkg/configs"
	"github.com/go-teal/teal/pkg/processing"
)

const RAW_SQL_DDS_DIM_ADDRESSES = `
SELECT
    lower(hex(SHA256(concat(wallet_address, currency)))) AS pk_id,
    wallet_address AS wallet_address,
    currency
FROM staging.addresses

`


const SQL_DDS_DIM_ADDRESSES_CREATE_TABLE = `
create table dds.dim_addresses
as (SELECT
    lower(hex(SHA256(concat(wallet_address, currency)))) AS pk_id,
    wallet_address AS wallet_address,
    currency
FROM staging.addresses
);

`
const SQL_DDS_DIM_ADDRESSES_INSERT = `
insert into dds.dim_addresses ({{ ModelFields }}) (SELECT
    lower(hex(SHA256(concat(wallet_address, currency)))) AS pk_id,
    wallet_address AS wallet_address,
    currency
FROM staging.addresses
)
`
const SQL_DDS_DIM_ADDRESSES_DROP_TABLE = `
drop table dds.dim_addresses
`
const SQL_DDS_DIM_ADDRESSES_TRUNCATE = `
delete from dds.dim_addresses where true;
truncate table dds.dim_addresses;
`




var ddsDimAddressesModelDescriptor = &models.SQLModelDescriptor{
	Name: 				"dds.dim_addresses",
	RawSQL: 			RAW_SQL_DDS_DIM_ADDRESSES,

	CreateTableSQL: 	SQL_DDS_DIM_ADDRESSES_CREATE_TABLE,
	InsertSQL: 			SQL_DDS_DIM_ADDRESSES_INSERT,
	DropTableSQL: 		SQL_DDS_DIM_ADDRESSES_DROP_TABLE,
	TruncateTableSQL: 	SQL_DDS_DIM_ADDRESSES_TRUNCATE,


	Upstreams: []string {

		"staging.addresses",

	},
	Downstreams: []string {

		"dds.fact_transactions",

	},
	ModelProfile:  &configs.ModelProfile{
		Name: 				"dim_addresses",
		Description: 		``,
		Stage: 				"dds",
		Connection: 		"default",
		Materialization: 	"table",
		IsDataFramed: 		false,
		PersistInputs: 		false,
		Tests: []*configs.TestProfile {

			{
				Name: 			"root.test_dim_addresses_unique",
			},

		},
	},
}

var ddsDimAddressesAsset processing.Asset = processing.InitSQLModelAsset(ddsDimAddressesModelDescriptor)
