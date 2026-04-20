package bnbox

import (
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/model/system"
)

const CUSTOMER_AUTHORITY_ID uint = 222

type CustomerRegister struct {
	Phone         string `json:"phone" form:"phone" binding:"required"`       // 手机号
	Password      string `json:"password" form:"password" binding:"required"` // 密码
	RealName      string `json:"realname" form:"realname"`                    // 真实姓名
	IDNum         string `json:"idnum" form:"idnum"`                          // 身份证号
	AgentId       uint   `json:"agentId" form:"agentId"`                      // 所属代理商ID
	RecommendCode string `json:"recommendCode" form:"recommendCode"`          // 推荐码
}
type CustomerUpdate struct {
	ID       uint   `json:"id" form:"id" binding:"required"`                                            // 主键ID
	Phone    string `json:"phone" form:"phone" binding:"required"`                                      // 手机号
	RealName string `json:"realname" form:"realname"`                                                   // 真实姓名
	IDNum    string `json:"idnum" form:"idnum"`                                                         // 身份证号
	UserId   uint   `json:"userId" form:"userId" gorm:"uniqueIndex;column:user_id;" binding:"required"` //关联用户ID
}

// 客户 结构体  CustomerUser
type CustomerUser struct {
	global.GVA_MODEL
	Realname      string `json:"realname" form:"realname" gorm:"column:realname;" binding:"required"` //姓名
	IDNum         string `json:"idnum" form:"idnum" gorm:"column:idnum;" binding:"required"`          //身份证号
	AgentId       uint   `json:"agentId" form:"agentId" gorm:"column:agent_id;"`                      //所属代理商
	RecommendCode string `json:"recommendCode" form:"recommendCode" gorm:"column:recommend_code;"`    //推荐码
	UserId        uint   `json:"userId" form:"userId" gorm:"uniqueIndex;column:user_id;"`             //关联用户ID
	//关联用户
	User system.SysUser `gorm:"foreignKey:UserId;references:ID"`
}

// TableName 客户 CustomerUser自定义表名 sys_customer_user
func (CustomerUser) TableName() string {
	return "sys_customer_user"
}
