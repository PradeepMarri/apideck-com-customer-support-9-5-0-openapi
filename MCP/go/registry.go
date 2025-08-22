package main

import (
	"github.com/customer-support/mcp-server/config"
	"github.com/customer-support/mcp-server/models"
	tools_customers "github.com/customer-support/mcp-server/tools/customers"
)

func GetAll(cfg *config.APIConfig) []models.Tool {
	return []models.Tool{
		tools_customers.CreateCustomersallTool(cfg),
		tools_customers.CreateCustomersaddTool(cfg),
		tools_customers.CreateCustomersdeleteTool(cfg),
		tools_customers.CreateCustomersoneTool(cfg),
		tools_customers.CreateCustomersupdateTool(cfg),
	}
}
