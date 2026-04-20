package initialize

import (
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/model/bnbox"
)

func bizModel() error {
	db := global.GVA_DB
	err := db.AutoMigrate(bnbox.AgentUser{}, bnbox.CustomerUser{}, bnbox.Device{})
	if err != nil {
		return err
	}
	return nil
}
