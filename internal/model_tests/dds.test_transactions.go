package modeltests

import (
	"github.com/go-teal/teal/pkg/models"
	"github.com/go-teal/teal/pkg/configs"
	"github.com/go-teal/teal/pkg/processing"
)

const RAW_SQL_DDS_TEST_TRANSACTIONS = `
SELECT pk_id, COUNT(pk_id) AS c FROM dds.fact_transactions GROUP BY pk_id HAVING COUNT(pk_id) > 1
`

const COUNT_TEST_SQL_DDS_TEST_TRANSACTIONS = `
select count(*) as test_count from
(
SELECT pk_id, COUNT(pk_id) AS c FROM dds.fact_transactions GROUP BY pk_id HAVING COUNT(pk_id) > 1
) as teal_test_src having count(*) > 0 limit 1
`


var ddsTestTransactionsTestDescriptor = &models.SQLModelTestDescriptor{
	Name: 				"dds.test_transactions",
	RawSQL: 			RAW_SQL_DDS_TEST_TRANSACTIONS,
	CountTestSQL: 		COUNT_TEST_SQL_DDS_TEST_TRANSACTIONS,
	TestProfile: 		&configs.TestProfile {
		Name: 				"dds.test_transactions",
		Description: 		``,
		Stage: 				"dds",
		Connection: 		"default",
	},
}

var ddsTestTransactionsSimpleTestCase = processing.InitSQLModelTesting(ddsTestTransactionsTestDescriptor)
