package bnbox

import api "github.com/flipped-aurora/gin-vue-admin/server/api/v1"

type RouterGroup struct {
	AgentUserRouter
	CustomerUserRouter
	DeviceRouter
}

var (
	agentUserApi    = api.ApiGroupApp.BnboxApiGroup.AgentUserApi
	customerUserApi = api.ApiGroupApp.BnboxApiGroup.CustomerUserApi
	deviceApi       = api.ApiGroupApp.BnboxApiGroup.DeviceApi
)
