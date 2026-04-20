package bnbox

import (
	"github.com/flipped-aurora/gin-vue-admin/server/middleware"
	"github.com/gin-gonic/gin"
)

type CustomerUserRouter struct{}

// InitCustomerUserRouter 初始化 客户 路由信息
func (s *CustomerUserRouter) InitCustomerUserRouter(Router *gin.RouterGroup, PublicRouter *gin.RouterGroup) {
	customerUserRouter := Router.Group("customerUser").Use(middleware.OperationRecord())
	customerUserRouterWithoutRecord := Router.Group("customerUser")
	customerUserRouterWithoutAuth := PublicRouter.Group("customerUser")
	{

		customerUserRouter.DELETE("deleteCustomerUser", customerUserApi.DeleteCustomerUser)           // 删除客户
		customerUserRouter.DELETE("deleteCustomerUserByIds", customerUserApi.DeleteCustomerUserByIds) // 批量删除客户
		customerUserRouter.PUT("updateCustomerUser", customerUserApi.UpdateCustomerUser)              // 更新客户
	}
	{
		customerUserRouterWithoutRecord.GET("findCustomerUser", customerUserApi.FindCustomerUser)       // 根据ID获取客户
		customerUserRouterWithoutRecord.GET("getCustomerUserList", customerUserApi.GetCustomerUserList) // 获取客户列表
	}
	{
		customerUserRouterWithoutAuth.GET("getCustomerUserDataSource", customerUserApi.GetCustomerUserDataSource) // 获取客户数据源
		customerUserRouterWithoutAuth.GET("getCustomerUserPublic", customerUserApi.GetCustomerUserPublic)         // 客户开放接口
		customerUserRouterWithoutAuth.POST("createCustomerUser", customerUserApi.CreateCustomerUser)              // 新建客户
	}
}
