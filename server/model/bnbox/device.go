
// 自动生成模板Device
package bnbox
import (
	"github.com/flipped-aurora/gin-vue-admin/server/global"
)

// 设备管理 结构体  Device
type Device struct {
    global.GVA_MODEL
  Sn  *string `json:"sn" form:"sn" gorm:"column:sn;" binding:"required"`  //设备编号
}


// TableName 设备管理 Device自定义表名 sys_device
func (Device) TableName() string {
    return "sys_device"
}





