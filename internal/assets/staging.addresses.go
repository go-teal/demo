

package assets

import (
	"github.com/go-teal/teal/pkg/models"
	"github.com/go-teal/teal/pkg/configs"
	"github.com/go-teal/teal/pkg/processing"
)

const RAW_SQL_STAGING_ADDRESSES = `
SELECT
    id,
    wallet_id,
    wallet_address,
    currency
FROM raw_source.addresses
`


const SQL_STAGING_ADDRESSES_CREATE_TABLE = `
create table staging.addresses
as (SELECT
    id,
    wallet_id,
    wallet_address,
    currency
FROM raw_source.addresses);

`
const SQL_STAGING_ADDRESSES_INSERT = `
insert into staging.addresses ({{ ModelFields }}) (SELECT
    id,
    wallet_id,
    wallet_address,
    currency
FROM raw_source.addresses)
`
const SQL_STAGING_ADDRESSES_DROP_TABLE = `
drop table staging.addresses
`
const SQL_STAGING_ADDRESSES_TRUNCATE = `
delete from staging.addresses where true;
truncate table staging.addresses;
`




var stagingAddressesModelDescriptor = &models.SQLModelDescriptor{
	Name: 				"staging.addresses",
	RawSQL: 			RAW_SQL_STAGING_ADDRESSES,

	CreateTableSQL: 	SQL_STAGING_ADDRESSES_CREATE_TABLE,
	InsertSQL: 			SQL_STAGING_ADDRESSES_INSERT,
	DropTableSQL: 		SQL_STAGING_ADDRESSES_DROP_TABLE,
	TruncateTableSQL: 	SQL_STAGING_ADDRESSES_TRUNCATE,


	Upstreams: []string {

	},
	Downstreams: []string {

		"dds.dim_addresses",

		"mart2.mart_addresses",

	},
	ModelProfile:  &configs.ModelProfile{
		Name: 				"addresses",
		Description: 		``,
		Stage: 				"staging",
		Connection: 		"default",
		Materialization: 	"table",
		IsDataFramed: 		true,
		PersistInputs: 		false,
		Tests: []*configs.TestProfile {

		},
	},
}

var stagingAddressesAsset processing.Asset = processing.InitSQLModelAsset(stagingAddressesModelDescriptor)
