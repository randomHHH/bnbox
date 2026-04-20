// 自动生成模板AgentUser
package bnbox

import (
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/model/system"
)

const AGENT_AUTHORITY_ID uint = 111

type AgentRegister struct {
	Phone          string `json:"phone" form:"phone" binding:"required"`                                         // 手机号
	Password       string `json:"password" form:"password" binding:"required"`                                   // 密码
	RealName       string `json:"realname" form:"realname"`                                                      // 真实姓名
	IDNum          string `json:"idnum" form:"idnum"`                                                            // 身份证号
	RecommendCode  string `json:"recommendCode" form:"recommendCode" gorm:"uniqueIndex;column:recommend_code;"`  //推荐码
	CommissionRate int64  `json:"commissionRate" form:"commissionRate" gorm:"default:0;column:commission_rate;"` //代理商费率
}

type AgentUpdate struct {
	ID             uint   `json:"id" form:"id" binding:"required"`                                               // 主键ID
	Phone          string `json:"phone" form:"phone" binding:"required"`                                         // 手机号
	RealName       string `json:"realname" form:"realname"`                                                      // 真实姓名
	IDNum          string `json:"idnum" form:"idnum"`                                                            // 身份证号
	RecommendCode  string `json:"recommendCode" form:"recommendCode" gorm:"uniqueIndex;column:recommend_code;"`  //推荐码
	CommissionRate int64  `json:"commissionRate" form:"commissionRate" gorm:"default:0;column:commission_rate;"` //代理商费率
	UserId         uint   `json:"userId" form:"userId" gorm:"uniqueIndex;column:user_id;" binding:"required"`    //关联用户ID

}

// 代理商 结构体  AgentUser
type AgentUser struct {
	global.GVA_MODEL
	Realname       string `json:"realname" form:"realname" gorm:"column:realname;" binding:"required"`           //代理商姓名
	IDNum          string `json:"idnum" form:"idnum" gorm:"column:idnum;" binding:"required"`                    //代理商身份证
	RecommendCode  string `json:"recommendCode" form:"recommendCode" gorm:"uniqueIndex;column:recommend_code;"`  //推荐码
	CommissionRate int64  `json:"commissionRate" form:"commissionRate" gorm:"default:0;column:commission_rate;"` //代理商费率
	UserId         uint   `json:"userId" form:"userId" gorm:"uniqueIndex;column:user_id;" binding:"required"`    //关联用户ID

	// 新增：下级商户统计
	CustomerCount int64 `json:"customerCount" gorm:"-"` // 下级商户数量
	//关联用户
	User system.SysUser `gorm:"foreignKey:UserId;references:ID"`
}

// TableName 代理商 AgentUser自定义表名 sys_agent_user
func (AgentUser) TableName() string {
	return "sys_agent_user"
}
