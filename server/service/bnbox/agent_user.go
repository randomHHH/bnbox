package bnbox

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/model/bnbox"
	bnboxReq "github.com/flipped-aurora/gin-vue-admin/server/model/bnbox/request"
	"github.com/flipped-aurora/gin-vue-admin/server/model/system"
	"github.com/flipped-aurora/gin-vue-admin/server/utils"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type AgentUserService struct{}

// CreateAgentUser 创建代理商记录
// Author [yourname](https://github.com/yourname)
func (agentUserService *AgentUserService) CreateAgentUser(ctx context.Context, agentUser *bnbox.AgentUser) (err error) {
	err = global.GVA_DB.Create(agentUser).Error
	return err
}

// CreateAgentUserWithTransaction 创建用户和代理商（带事务）
func (agentUserService *AgentUserService) CreateAgentUserWithTransaction(
	ctx context.Context,
	agentRegister *bnbox.AgentRegister,
) (agentUser *bnbox.AgentUser, err error) {

	err = global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		// 1. 检查手机号是否已注册
		var existingUser system.SysUser
		if !errors.Is(tx.Where("phone = ?", agentRegister.Phone).First(&existingUser).Error, gorm.ErrRecordNotFound) {
			return errors.New("手机号已注册")
		}

		// 2. 创建系统用户
		sysUser := system.SysUser{
			Username:    agentRegister.Phone,
			Password:    utils.BcryptHash(agentRegister.Password),
			NickName:    "代理" + agentRegister.Phone[len(agentRegister.Phone)-4:],
			Phone:       agentRegister.Phone,
			UUID:        uuid.New(),
			AuthorityId: bnbox.AGENT_AUTHORITY_ID,
			Enable:      1,
			Authorities: []system.SysAuthority{
				{AuthorityId: bnbox.AGENT_AUTHORITY_ID}, // 代理商角色
			},
		}

		if err := tx.Create(&sysUser).Error; err != nil {
			return err
		}

		// 2. 如果没有填写推荐码，则自动生成
		recommendCode := agentRegister.RecommendCode
		if recommendCode == "" {
			// 生成8位推荐码：手机号后4位 + 随机4位
			recommendCode = agentRegister.Phone[len(agentRegister.Phone)-4:] + fmt.Sprintf("%04d", time.Now().UnixNano()%10000)

			// 检查推荐码是否已存在，如果存在则加1直到不冲突
			for {
				var count int64
				tx.Model(&bnbox.AgentUser{}).Where("recommend_code = ?", recommendCode).Count(&count)
				if count == 0 {
					break
				}
				recommendCode = agentRegister.Phone[len(agentRegister.Phone)-4:] + fmt.Sprintf("%04d", time.Now().UnixNano()%10000)
			}
		}

		// 3. 创建代理商记录并关联用户ID
		realName := agentRegister.RealName
		agentUser = &bnbox.AgentUser{
			Realname:       realName,
			IDNum:          agentRegister.IDNum,
			RecommendCode:  recommendCode,
			CommissionRate: agentRegister.CommissionRate,
			UserId:         sysUser.ID,
		}

		if err := tx.Create(agentUser).Error; err != nil {
			return err
		}

		return nil
	})

	return agentUser, err
}

// DeleteAgentUser 删除代理商记录
// Author [yourname](https://github.com/yourname)
func (agentUserService *AgentUserService) DeleteAgentUser(ctx context.Context, ID string) (err error) {

	err = global.GVA_DB.Transaction(func(tx *gorm.DB) error {

		info, err := agentUserService.GetAgentUser(ctx, ID)
		if err != nil {
			global.GVA_LOG.Error("查询代理商失败!", zap.Error(err))
			return err
		}

		// 删除代理商关联的用户
		err = global.GVA_DB.Delete(&system.SysUser{}, "id = ?", info.UserId).Error
		if err != nil {
			return err
		}

		err = global.GVA_DB.Delete(&bnbox.AgentUser{}, "id = ?", ID).Error
		if err != nil {
			return err
		}
		return nil
	})

	return err
}

// DeleteAgentUserByIds 批量删除代理商记录
// Author [yourname](https://github.com/yourname)
func (agentUserService *AgentUserService) DeleteAgentUserByIds(ctx context.Context, IDs []string) (err error) {
	err = global.GVA_DB.Delete(&[]bnbox.AgentUser{}, "id in ?", IDs).Error
	return err
}

// UpdateAgentUser 更新代理商记录
// Author [yourname](https://github.com/yourname)
func (agentUserService *AgentUserService) UpdateAgentUser(ctx context.Context, agentUser bnbox.AgentUpdate) (err error) {
	return global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		//查询手机号是否重复
		var existingUser system.SysUser
		if !errors.Is(tx.Where("(phone = ? or username = ?) and id <> ?", agentUser.Phone, agentUser.Phone, agentUser.UserId).First(&existingUser).Error, gorm.ErrRecordNotFound) {
			return errors.New("手机号已注册")
		}

		agentUpdateData := map[string]interface{}{
			"realname":        agentUser.RealName,
			"idnum":           agentUser.IDNum,
			"commission_rate": agentUser.CommissionRate,
			"recommend_code":  agentUser.RecommendCode,
		}

		// 2. 更新客户表基本信息
		if err := tx.Model(&bnbox.AgentUser{}).
			Where("id = ?", agentUser.ID).
			Updates(agentUpdateData).Error; err != nil {
			return err
		}

		// 3. 更新关联的用户表信息 (比如手机号)
		// 注意：这里必须指定 UserId，且只更新需要的字段
		if agentUser.UserId != 0 {
			updateData := map[string]interface{}{
				"phone":    agentUser.Phone,
				"username": agentUser.Phone,
			}
			if err := tx.Model(&system.SysUser{}).
				Where("id = ?", agentUser.UserId).
				Updates(updateData).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

// GetAgentUser 根据ID获取代理商记录
// Author [yourname](https://github.com/yourname)
func (agentUserService *AgentUserService) GetAgentUser(ctx context.Context, ID string) (agentUser bnbox.AgentUser, err error) {
	err = global.GVA_DB.Preload("User", func(db *gorm.DB) *gorm.DB {
		return db.Select("id,phone,username")
	}).Where("id = ?", ID).First(&agentUser).Error
	if err != nil {
		return
	}

	// 统计下级商户数量
	var count int64
	global.GVA_DB.Model(&bnbox.CustomerUser{}).Where("agent_id = ?", agentUser.ID).Count(&count)
	agentUser.CustomerCount = count
	return
}

// GetAgentUserInfoList 分页获取代理商记录
// Author [yourname](https://github.com/yourname)
func (agentUserService *AgentUserService) GetAgentUserInfoList(ctx context.Context, info bnboxReq.AgentUserSearch) (list []bnbox.AgentUser, total int64, err error) {
	limit := info.PageSize
	offset := info.PageSize * (info.Page - 1)
	// 创建db
	db := global.GVA_DB.Model(&bnbox.AgentUser{})
	var agentUsers []bnbox.AgentUser
	// 如果有条件搜索 下方会自动创建搜索语句
	if len(info.CreatedAtRange) == 2 {
		db = db.Where("created_at BETWEEN ? AND ?", info.CreatedAtRange[0], info.CreatedAtRange[1])
	}

	if info.RecommendCode != nil && *info.RecommendCode != "" {
		db = db.Where("recommend_code = ?", *info.RecommendCode)
	}
	err = db.Count(&total).Error
	if err != nil {
		return
	}

	if limit != 0 {
		db = db.Limit(limit).Offset(offset)
	}

	err = db.Find(&agentUsers).Error
	// 循环统计每个代理商的下级商户数量
	for i := range agentUsers {
		var count int64
		global.GVA_DB.Model(&bnbox.CustomerUser{}).Where("agent_id = ?", agentUsers[i].ID).Count(&count)
		agentUsers[i].CustomerCount = count
	}
	return agentUsers, total, err
}
func (agentUserService *AgentUserService) GetAgentUserDataSource(ctx context.Context) (res map[string][]map[string]any, err error) {
	res = make(map[string][]map[string]any)

	userId := make([]map[string]any, 0)

	global.GVA_DB.Table("sys_users").Where("deleted_at IS NULL").Select("phone as label,id as value").Scan(&userId)
	res["userId"] = userId
	return
}
func (agentUserService *AgentUserService) GetAgentUserPublic(ctx context.Context) {
	// 此方法为获取数据源定义的数据
	// 请自行实现
}
