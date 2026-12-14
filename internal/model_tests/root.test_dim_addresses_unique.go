package modeltests

import (
	"github.com/go-teal/teal/pkg/models"
	"github.com/go-teal/teal/pkg/configs"
	"github.com/go-teal/teal/pkg/processing"
)

const RAW_SQL_ROOT_TEST_DIM_ADDRESSES_UNIQUE = `
SELECT pk_id, COUNT(pk_id) AS c FROM dds.dim_addresses GROUP BY pk_id HAVING COUNT(pk_id) > 1
`

const COUNT_TEST_SQL_ROOT_TEST_DIM_ADDRESSES_UNIQUE = `
select count(*) as test_count from
(
SELECT pk_id, COUNT(pk_id) AS c FROM dds.dim_addresses GROUP BY pk_id HAVING COUNT(pk_id) > 1
) as teal_test_src having count(*) > 0 limit 1
`


var rootTestDimAddressesUniqueTestDescriptor = &models.SQLModelTestDescriptor{
	Name: 				"root.test_dim_addresses_unique",
	RawSQL: 			RAW_SQL_ROOT_TEST_DIM_ADDRESSES_UNIQUE,
	CountTestSQL: 		COUNT_TEST_SQL_ROOT_TEST_DIM_ADDRESSES_UNIQUE,
	TestProfile: 		&configs.TestProfile {
		Name: 				"root.test_dim_addresses_unique",
		Description: 		``,
		Stage: 				"root",
		Connection: 		"default",
	},
}

var rootTestDimAddressesUniqueSimpleTestCase = processing.InitSQLModelTesting(rootTestDimAddressesUniqueTestDescriptor)
