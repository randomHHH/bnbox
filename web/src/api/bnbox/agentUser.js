import service from '@/utils/request'
// @Tags AgentUser
// @Summary 创建代理商
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.AgentUser true "创建代理商"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"创建成功"}"
// @Router /agentUser/createAgentUser [post]
export const createAgentUser = (data) => {
  return service({
    url: '/agentUser/createAgentUser',
    method: 'post',
    data
  })
}

// @Tags AgentUser
// @Summary 删除代理商
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.AgentUser true "删除代理商"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"删除成功"}"
// @Router /agentUser/deleteAgentUser [delete]
export const deleteAgentUser = (params) => {
  return service({
    url: '/agentUser/deleteAgentUser',
    method: 'delete',
    params
  })
}

// @Tags AgentUser
// @Summary 批量删除代理商
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.IdsReq true "批量删除代理商"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"删除成功"}"
// @Router /agentUser/deleteAgentUser [delete]
export const deleteAgentUserByIds = (params) => {
  return service({
    url: '/agentUser/deleteAgentUserByIds',
    method: 'delete',
    params
  })
}

// @Tags AgentUser
// @Summary 更新代理商
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.AgentUser true "更新代理商"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"更新成功"}"
// @Router /agentUser/updateAgentUser [put]
export const updateAgentUser = (data) => {
  return service({
    url: '/agentUser/updateAgentUser',
    method: 'put',
    data
  })
}

// @Tags AgentUser
// @Summary 用id查询代理商
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data query model.AgentUser true "用id查询代理商"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"查询成功"}"
// @Router /agentUser/findAgentUser [get]
export const findAgentUser = (params) => {
  return service({
    url: '/agentUser/findAgentUser',
    method: 'get',
    params
  })
}

// @Tags AgentUser
// @Summary 分页获取代理商列表
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data query request.PageInfo true "分页获取代理商列表"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"获取成功"}"
// @Router /agentUser/getAgentUserList [get]
export const getAgentUserList = (params) => {
  return service({
    url: '/agentUser/getAgentUserList',
    method: 'get',
    params
  })
}
// @Tags AgentUser
// @Summary 获取数据源
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Success 200 {string} string "{"success":true,"data":{},"msg":"查询成功"}"
// @Router /agentUser/findAgentUserDataSource [get]
export const getAgentUserDataSource = () => {
  return service({
    url: '/agentUser/getAgentUserDataSource',
    method: 'get',
  })
}

// @Tags AgentUser
// @Summary 不需要鉴权的代理商接口
// @Accept application/json
// @Produce application/json
// @Param data query bnboxReq.AgentUserSearch true "分页获取代理商列表"
// @Success 200 {object} response.Response{data=object,msg=string} "获取成功"
// @Router /agentUser/getAgentUserPublic [get]
export const getAgentUserPublic = () => {
  return service({
    url: '/agentUser/getAgentUserPublic',
    method: 'get',
  })
}
