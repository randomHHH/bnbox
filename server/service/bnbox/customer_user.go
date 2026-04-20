package bnbox

import (
	"context"
	"errors"

	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/model/bnbox"
	bnboxReq "github.com/flipped-aurora/gin-vue-admin/server/model/bnbox/request"
	"github.com/flipped-aurora/gin-vue-admin/server/model/system"
	"github.com/flipped-aurora/gin-vue-admin/server/utils"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type CustomerUserService struct{}

// CreateCustomerUser 创建客户记录
// Author [yourname](https://github.com/yourname)
func (customerUserService *CustomerUserService) CreateCustomerUser(ctx context.Context, customerUser *bnbox.CustomerUser) (err error) {
	err = global.GVA_DB.Create(customerUser).Error
	return err
}

// CreateCustomerUserWithTransaction 创建用户和客户（带事务）
func (customerUserService *CustomerUserService) CreateCustomerUserWithTransaction(
	ctx context.Context,
	customerRegister *bnbox.CustomerRegister,
) (customerUser *bnbox.CustomerUser, err error) {

	err = global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		// 1. 检查手机号是否已注册
		var existingUser system.SysUser
		if !errors.Is(tx.Where("phone = ?", customerRegister.Phone).First(&existingUser).Error, gorm.ErrRecordNotFound) {
			return errors.New("手机号已注册")
		}

		// 2. 创建系统用户
		sysUser := system.SysUser{
			Username:    customerRegister.Phone,
			Password:    utils.BcryptHash(customerRegister.Password),
			NickName:    "客户" + customerRegister.Phone[len(customerRegister.Phone)-4:],
			Phone:       customerRegister.Phone,
			UUID:        uuid.New(),
			AuthorityId: bnbox.CUSTOMER_AUTHORITY_ID,
			Enable:      1,
			Authorities: []system.SysAuthority{
				{AuthorityId: bnbox.CUSTOMER_AUTHORITY_ID}, // 客户角色
			},
		}

		if err := tx.Create(&sysUser).Error; err != nil {
			return err
		}

		// 3. 创建客户记录并关联用户ID
		realName := customerRegister.RealName
		customerUser = &bnbox.CustomerUser{
			Realname: realName,
			IDNum:    customerRegister.IDNum,
			UserId:   sysUser.ID,
		}

		// 检查推荐码是否存在，如果存在则关联代理商，否则不关联
		var agentUser bnbox.AgentUser
		tx.Where("recommend_code = ?", customerRegister.RecommendCode).First(&agentUser)

		// 存在则关联代理商
		if agentUser.ID != 0 {
			customerUser.AgentId = agentUser.ID
			customerUser.RecommendCode = agentUser.RecommendCode
		}

		if err := tx.Create(customerUser).Error; err != nil {
			return err
		}

		return nil
	})

	return customerUser, err
}

// DeleteCustomerUser 删除客户记录
// Author [yourname](https://github.com/yourname)
func (customerUserService *CustomerUserService) DeleteCustomerUser(ctx context.Context, ID string) (err error) {
	err = global.GVA_DB.Transaction(func(tx *gorm.DB) error {

		info, err := customerUserService.GetCustomerUser(ctx, ID)
		if err != nil {
			global.GVA_LOG.Error("查询客户失败!", zap.Error(err))
			return err
		}

		// 删除客户关联的用户
		err = global.GVA_DB.Delete(&system.SysUser{}, "id = ?", info.UserId).Error
		if err != nil {
			return err
		}

		err = global.GVA_DB.Delete(&bnbox.CustomerUser{}, "id = ?", ID).Error
		if err != nil {
			return err
		}
		return nil
	})

	return err
}

// DeleteCustomerUserByIds 批量删除客户记录
// Author [yourname](https://github.com/yourname)
func (customerUserService *CustomerUserService) DeleteCustomerUserByIds(ctx context.Context, IDs []string) (err error) {
	err = global.GVA_DB.Delete(&[]bnbox.CustomerUser{}, "id in ?", IDs).Error
	return err
}

// UpdateCustomerUser 更新客户记录
// Author [yourname](https://github.com/yourname)
func (customerUserService *CustomerUserService) UpdateCustomerUser(ctx context.Context, customerUser bnbox.CustomerUpdate) (err error) {
	return global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		//1. 查询手机号是否重复
		var existingUser system.SysUser
		if !errors.Is(tx.Where("(phone = ? or username = ?) and id <> ?", customerUser.Phone, customerUser.Phone, customerUser.UserId).First(&existingUser).Error, gorm.ErrRecordNotFound) {
			return errors.New("手机号已注册")
		}

		cusUpdateData := map[string]interface{}{
			"realname": customerUser.RealName,
			"idnum":    customerUser.IDNum,
		}

		// 2. 更新客户表基本信息
		if err := tx.Model(&bnbox.CustomerUser{}).
			Where("id = ?", customerUser.ID).
			Updates(cusUpdateData).Error; err != nil {
			return err
		}

		// 3. 更新关联的用户表信息 (比如手机号)
		// 注意：这里必须指定 UserId，且只更新需要的字段
		if customerUser.UserId != 0 {
			updateData := map[string]interface{}{
				"phone":    customerUser.Phone,
				"username": customerUser.Phone,
			}
			if err := tx.Model(&system.SysUser{}).
				Where("id = ?", customerUser.UserId).
				Updates(updateData).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

// GetCustomerUser 根据ID获取客户记录
// Author [yourname](https://github.com/yourname)
func (customerUserService *CustomerUserService) GetCustomerUser(ctx context.Context, ID string) (customerUser bnbox.CustomerUser, err error) {
	err = global.GVA_DB.Preload("User", func(db *gorm.DB) *gorm.DB {
		return db.Select("id,phone,username")
	}).Where("id = ?", ID).First(&customerUser).Error
	return
}

// GetCustomerUserInfoList 分页获取客户记录
// Author [yourname](https://github.com/yourname)
func (customerUserService *CustomerUserService) GetCustomerUserInfoList(ctx context.Context, info bnboxReq.CustomerUserSearch) (list []bnbox.CustomerUser, total int64, err error) {
	limit := info.PageSize
	offset := info.PageSize * (info.Page - 1)
	// 创建db
	db := global.GVA_DB.Model(&bnbox.CustomerUser{})
	var customerUsers []bnbox.CustomerUser
	// 如果有条件搜索 下方会自动创建搜索语句
	if len(info.CreatedAtRange) == 2 {
		db = db.Where("created_at BETWEEN ? AND ?", info.CreatedAtRange[0], info.CreatedAtRange[1])
	}

	err = db.Count(&total).Error
	if err != nil {
		return
	}

	if limit != 0 {
		db = db.Limit(limit).Offset(offset)
	}

	err = db.Order("id desc").Find(&customerUsers).Error
	return customerUsers, total, err
}

func (customerUserService *CustomerUserService) GetCustomerUserDataSource(ctx context.Context) (res map[string][]map[string]any, err error) {
	res = make(map[string][]map[string]any)

	agentId := make([]map[string]any, 0)

	global.GVA_DB.Table("sys_agent_user").Where("deleted_at IS NULL").Select("realname as label,id as value").Scan(&agentId)
	res["agentId"] = agentId
	return
}
func (customerUserService *CustomerUserService) GetCustomerUserPublic(ctx context.Context) {
	// 此方法为获取数据源定义的数据
	// 请自行实现
}
