
package bnbox

import (
	"context"
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/model/bnbox"
    bnboxReq "github.com/flipped-aurora/gin-vue-admin/server/model/bnbox/request"
)

type DeviceService struct {}
// CreateDevice 创建设备管理记录
// Author [yourname](https://github.com/yourname)
func (deviceService *DeviceService) CreateDevice(ctx context.Context, device *bnbox.Device) (err error) {
	err = global.GVA_DB.Create(device).Error
	return err
}

// DeleteDevice 删除设备管理记录
// Author [yourname](https://github.com/yourname)
func (deviceService *DeviceService)DeleteDevice(ctx context.Context, ID string) (err error) {
	err = global.GVA_DB.Delete(&bnbox.Device{},"id = ?",ID).Error
	return err
}

// DeleteDeviceByIds 批量删除设备管理记录
// Author [yourname](https://github.com/yourname)
func (deviceService *DeviceService)DeleteDeviceByIds(ctx context.Context, IDs []string) (err error) {
	err = global.GVA_DB.Delete(&[]bnbox.Device{},"id in ?",IDs).Error
	return err
}

// UpdateDevice 更新设备管理记录
// Author [yourname](https://github.com/yourname)
func (deviceService *DeviceService)UpdateDevice(ctx context.Context, device bnbox.Device) (err error) {
	err = global.GVA_DB.Model(&bnbox.Device{}).Where("id = ?",device.ID).Updates(&device).Error
	return err
}

// GetDevice 根据ID获取设备管理记录
// Author [yourname](https://github.com/yourname)
func (deviceService *DeviceService)GetDevice(ctx context.Context, ID string) (device bnbox.Device, err error) {
	err = global.GVA_DB.Where("id = ?", ID).First(&device).Error
	return
}
// GetDeviceInfoList 分页获取设备管理记录
// Author [yourname](https://github.com/yourname)
func (deviceService *DeviceService)GetDeviceInfoList(ctx context.Context, info bnboxReq.DeviceSearch) (list []bnbox.Device, total int64, err error) {
	limit := info.PageSize
	offset := info.PageSize * (info.Page - 1)
    // 创建db
	db := global.GVA_DB.Model(&bnbox.Device{})
    var devices []bnbox.Device
    // 如果有条件搜索 下方会自动创建搜索语句
    if len(info.CreatedAtRange) == 2 {
     db = db.Where("created_at BETWEEN ? AND ?", info.CreatedAtRange[0], info.CreatedAtRange[1])
    }
    
    if info.Sn != nil && *info.Sn != "" {
        db = db.Where("sn LIKE ?", "%"+ *info.Sn+"%")
    }
	err = db.Count(&total).Error
	if err!=nil {
    	return
    }

	if limit != 0 {
       db = db.Limit(limit).Offset(offset)
    }

	err = db.Find(&devices).Error
	return  devices, total, err
}
func (deviceService *DeviceService)GetDevicePublic(ctx context.Context) {
    // 此方法为获取数据源定义的数据
    // 请自行实现
}
