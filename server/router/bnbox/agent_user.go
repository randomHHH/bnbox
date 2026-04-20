package bnbox

import (
	"github.com/flipped-aurora/gin-vue-admin/server/middleware"
	"github.com/gin-gonic/gin"
)

type AgentUserRouter struct{}

// InitAgentUserRouter 初始化 代理商 路由信息
func (s *AgentUserRouter) InitAgentUserRouter(Router *gin.RouterGroup, PublicRouter *gin.RouterGroup) {
	agentUserRouter := Router.Group("agentUser").Use(middleware.OperationRecord())
	agentUserRouterWithoutRecord := Router.Group("agentUser")
	agentUserRouterWithoutAuth := PublicRouter.Group("agentUser")
	{

		agentUserRouter.DELETE("deleteAgentUser", agentUserApi.DeleteAgentUser)           // 删除代理商
		agentUserRouter.DELETE("deleteAgentUserByIds", agentUserApi.DeleteAgentUserByIds) // 批量删除代理商
		agentUserRouter.PUT("updateAgentUser", agentUserApi.UpdateAgentUser)              // 更新代理商
	}
	{
		agentUserRouterWithoutRecord.GET("findAgentUser", agentUserApi.FindAgentUser)       // 根据ID获取代理商
		agentUserRouterWithoutRecord.GET("getAgentUserList", agentUserApi.GetAgentUserList) // 获取代理商列表
	}
	{
		agentUserRouterWithoutAuth.GET("getAgentUserDataSource", agentUserApi.GetAgentUserDataSource) // 获取代理商数据源
		agentUserRouterWithoutAuth.GET("getAgentUserPublic", agentUserApi.GetAgentUserPublic)         // 代理商开放接口
		agentUserRouterWithoutAuth.POST("createAgentUser", agentUserApi.CreateAgentUser)              // 新建代理商
	}
}
