package bnbox

import (
	"github.com/flipped-aurora/gin-vue-admin/server/middleware"
	"github.com/gin-gonic/gin"
)

type DeviceRouter struct {}

// InitDeviceRouter 初始化 设备管理 路由信息
func (s *DeviceRouter) InitDeviceRouter(Router *gin.RouterGroup,PublicRouter *gin.RouterGroup) {
	deviceRouter := Router.Group("device").Use(middleware.OperationRecord())
	deviceRouterWithoutRecord := Router.Group("device")
	deviceRouterWithoutAuth := PublicRouter.Group("device")
	{
		deviceRouter.POST("createDevice", deviceApi.CreateDevice)   // 新建设备管理
		deviceRouter.DELETE("deleteDevice", deviceApi.DeleteDevice) // 删除设备管理
		deviceRouter.DELETE("deleteDeviceByIds", deviceApi.DeleteDeviceByIds) // 批量删除设备管理
		deviceRouter.PUT("updateDevice", deviceApi.UpdateDevice)    // 更新设备管理
	}
	{
		deviceRouterWithoutRecord.GET("findDevice", deviceApi.FindDevice)        // 根据ID获取设备管理
		deviceRouterWithoutRecord.GET("getDeviceList", deviceApi.GetDeviceList)  // 获取设备管理列表
	}
	{
	    deviceRouterWithoutAuth.GET("getDevicePublic", deviceApi.GetDevicePublic)  // 设备管理开放接口
	}
}
