
package request

import (
	"github.com/flipped-aurora/gin-vue-admin/server/model/common/request"
	"time"
)

type AgentUserSearch struct{
    CreatedAtRange []time.Time `json:"createdAtRange" form:"createdAtRange[]"`
      RecommendCode  *string `json:"recommendCode" form:"recommendCode"` 
    request.PageInfo
}
