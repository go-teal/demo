package modeltests

import (
	"github.com/go-teal/teal/pkg/processing"
)

var ProjectTests = map[string] processing.ModelTesting{

	"root.test_dim_addresses_unique":rootTestDimAddressesUniqueSimpleTestCase,

	"dds.test_transactions":ddsTestTransactionsSimpleTestCase,

}


