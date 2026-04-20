package bnbox

import "github.com/flipped-aurora/gin-vue-admin/server/service"

type ApiGroup struct {
	AgentUserApi
	CustomerUserApi
	DeviceApi
}

var (
	agentUserService    = service.ServiceGroupApp.BnboxServiceGroup.AgentUserService
	customerUserService = service.ServiceGroupApp.BnboxServiceGroup.CustomerUserService
	deviceService       = service.ServiceGroupApp.BnboxServiceGroup.DeviceService
)
