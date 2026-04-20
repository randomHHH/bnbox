<template>
  <div>
    <div class="gva-search-box">
      <el-form ref="elSearchFormRef" :inline="true" :model="searchInfo" class="demo-form-inline"
        @keyup.enter="onSubmit">
        <el-form-item label="创建日期" prop="createdAtRange">
          <template #label>
            <span>
              创建日期
              <el-tooltip content="搜索范围是开始日期（包含）至结束日期（不包含）">
                <el-icon>
                  <QuestionFilled />
                </el-icon>
              </el-tooltip>
            </span>
          </template>

          <el-date-picker v-model="searchInfo.createdAtRange" class="!w-380px" type="datetimerange" range-separator="至"
            start-placeholder="开始时间" end-placeholder="结束时间" />
        </el-form-item>

        <el-form-item label="推荐码" prop="recommendCode">
          <el-input v-model="searchInfo.recommendCode" placeholder="搜索条件" />
        </el-form-item>


        <template v-if="showAllQuery">
          <!-- 将需要控制显示状态的查询条件添加到此范围内 -->
        </template>

        <el-form-item>
          <el-button type="primary" icon="search" @click="onSubmit">查询</el-button>
          <el-button icon="refresh" @click="onReset">重置</el-button>
          <el-button link type="primary" icon="arrow-down" @click="showAllQuery = true"
            v-if="!showAllQuery">展开</el-button>
          <el-button link type="primary" icon="arrow-up" @click="showAllQuery = false" v-else>收起</el-button>
        </el-form-item>
      </el-form>
    </div>
    <div class="gva-table-box">
      <div class="gva-btn-list">
        <el-button type="primary" icon="plus" @click="openDialog()">新增</el-button>
        <el-button icon="delete" style="margin-left: 10px;" :disabled="!multipleSelection.length"
          @click="onDelete">删除</el-button>

      </div>
      <el-table ref="multipleTable" style="width: 100%" tooltip-effect="dark" :data="tableData" row-key="ID"
        @selection-change="handleSelectionChange">
        <el-table-column type="selection" width="55" />

        <el-table-column sortable align="left" label="日期" prop="CreatedAt" width="180">
          <template #default="scope">{{ formatDate(scope.row.CreatedAt) }}</template>
        </el-table-column>

        <el-table-column align="left" label="代理商姓名" prop="realname" width="120" />

        <el-table-column align="left" label="代理商身份证" prop="idnum" width="120" />

        <el-table-column align="left" label="推荐码" prop="recommendCode" width="120" />

        <el-table-column align="left" label="代理商费率%" prop="commissionRate" width="120" />
        <el-table-column align="left" label="下级商户数量" prop="customerCount" width="120">
          <template #default="scope">
            <el-tag type="info">{{ scope.row.customerCount || 0 }}</el-tag>
          </template>
        </el-table-column>
        <!-- 
        <el-table-column align="left" label="关联用户" prop="userId" width="120">
          <template #default="scope">
            <span>{{ filterDataSource(dataSource.userId, scope.row.userId) }}</span>
          </template>
        </el-table-column> -->
        <el-table-column align="left" label="操作" fixed="right" :min-width="appStore.operateMinWith">
          <template #default="scope">
            <el-button type="primary" link class="table-button" @click="getDetails(scope.row)"><el-icon
                style="margin-right: 5px">
                <InfoFilled />
              </el-icon>查看</el-button>
            <el-button type="primary" link icon="edit" class="table-button"
              @click="updateAgentUserFunc(scope.row)">编辑</el-button>
            <el-button type="primary" link icon="delete" @click="deleteRow(scope.row)">删除</el-button>
            <el-button type="primary" link icon="edit" @click="changePasswordFunc(scope.row)">修改密码</el-button>

          </template>
        </el-table-column>
      </el-table>
      <div class="gva-pagination">
        <el-pagination layout="total, sizes, prev, pager, next, jumper" :current-page="page" :page-size="pageSize"
          :page-sizes="[10, 30, 50, 100]" :total="total" @current-change="handleCurrentChange"
          @size-change="handleSizeChange" />
      </div>
    </div>
    <el-drawer destroy-on-close :size="appStore.drawerSize" v-model="dialogFormVisible" :show-close="false"
      :before-close="closeDialog">
      <template #header>
        <div class="flex justify-between items-center">
          <span class="text-lg">{{ type === 'create' ? '新增' : '编辑' }}</span>
          <div>
            <el-button :loading="btnLoading" type="primary" @click="enterDialog">确 定</el-button>
            <el-button @click="closeDialog">取 消</el-button>
          </div>
        </div>
      </template>

      <el-form :model="formData" label-position="top" ref="elFormRef" :rules="rule" label-width="80px">
        <el-form-item label="手机号:" prop="phone">
          <el-input v-model="formData.phone" :clearable="true" placeholder="请输入手机号" />
        </el-form-item>
        <el-form-item v-if="type === 'create'" label="密码:" prop="password">
          <el-input v-model="formData.password" type="password" show-password placeholder="请输入密码" />
        </el-form-item>
        <el-form-item label="代理商姓名:" prop="realname">
          <el-input v-model="formData.realname" :clearable="true" placeholder="请输入代理商姓名" />
        </el-form-item>
        <el-form-item label="代理商身份证:" prop="idnum">
          <el-input v-model="formData.idnum" :clearable="true" placeholder="请输入代理商身份证" />
        </el-form-item>
        <el-form-item label="推荐码:" prop="recommendCode">
          <el-input v-model="formData.recommendCode" :clearable="true" placeholder="请输入推荐码" />
        </el-form-item>
        <el-form-item label="代理商费率%:" prop="commissionRate">
          <el-input v-model.number="formData.commissionRate" :clearable="true" placeholder="请输入代理商费率" />
        </el-form-item>

      </el-form>
    </el-drawer>

    <el-drawer destroy-on-close :size="appStore.drawerSize" v-model="detailShow" :show-close="true"
      :before-close="closeDetailShow" title="查看">
      <el-descriptions :column="1" border>
        <el-descriptions-item label="手机号">
          {{ detailForm.phone }}
        </el-descriptions-item>
        <el-descriptions-item label="代理商姓名">
          {{ detailForm.realname }}
        </el-descriptions-item>
        <el-descriptions-item label="代理商身份证">
          {{ detailForm.idnum }}
        </el-descriptions-item>
        <el-descriptions-item label="推荐码">
          {{ detailForm.recommendCode }}
        </el-descriptions-item>
        <el-descriptions-item label="代理商费率">
          {{ detailForm.commissionRate }}
        </el-descriptions-item>
        <el-descriptions-item label="下级商户数量">
          {{ detailForm.customerCount || 0 }}
        </el-descriptions-item>
      </el-descriptions>
    </el-drawer>

    <el-drawer v-model="pwdDialog" title="修改密码" @close="pwd = ''">
      <el-form label-position="top">
        <el-form-item label="新密码">
          <el-input v-model="pwd" placeholder="请输入新密码" show-password />
        </el-form-item>
        <el-button type="primary" @click="submitPwd">确定修改</el-button>
      </el-form>
    </el-drawer>

  </div>
</template>

<script setup>
import {
  getAgentUserDataSource,
  createAgentUser,
  deleteAgentUser,
  deleteAgentUserByIds,
  updateAgentUser,
  findAgentUser,
  getAgentUserList
} from '@/api/bnbox/agentUser'
import {
  resetPassword
} from '@/api/user'
// 全量引入格式化工具 请按需保留
import { getDictFunc, formatDate, formatBoolean, filterDict, filterDataSource, returnArrImg, onDownloadFile } from '@/utils/format'
import { ElMessage, ElMessageBox } from 'element-plus'
import { ref, reactive } from 'vue'
import { useAppStore } from "@/pinia"

const pwd = ref('')
const pwdDialog = ref(false)
const curUserId = ref(null)


defineOptions({
  name: 'AgentUser'
})

// 提交按钮loading
const btnLoading = ref(false)
const appStore = useAppStore()

// 控制更多查询条件显示/隐藏状态
const showAllQuery = ref(false)

// 自动化生成的字典（可能为空）以及字段
const formData = ref({
  realname: '',
  idnum: '',
  recommendCode: '',
  commissionRate: undefined,
  userId: undefined,
  phone: '',
  password: '',
})
const dataSource = ref([])
const getDataSourceFunc = async () => {
  const res = await getAgentUserDataSource()
  if (res.code === 0) {
    dataSource.value = res.data
  }
}
getDataSourceFunc()

const validatePassword = (rule, value, callback) => {
  if (type.value === 'create') {
    if (!value || value.trim() === '') {
      callback(new Error('请输入密码'))
    } else if (value.length < 6) {
      callback(new Error('密码至少6位'))
    } else {
      callback()
    }
  } else {
    // 编辑时不需要验证密码
    callback()
  }
}

// 验证规则
const rule = reactive({
  phone: [{
    required: true,
    message: '请输入手机号',
    trigger: ['input', 'blur'],
  }],
  password: [{
    validator: validatePassword,
    trigger: ['input', 'blur'],
  }],
  realname: [{
    required: true,
    message: '',
    trigger: ['input', 'blur'],
  },
  {
    whitespace: true,
    message: '不能只输入空格',
    trigger: ['input', 'blur'],
  }
  ],
  idnum: [{
    required: true,
    message: '',
    trigger: ['input', 'blur'],
  },
  {
    whitespace: true,
    message: '不能只输入空格',
    trigger: ['input', 'blur'],
  }
  ],
  userId: [{
    required: true,
    message: '',
    trigger: ['input', 'blur'],
  },
  ],
})

const elFormRef = ref()
const elSearchFormRef = ref()

// =========== 表格控制部分 ===========
const page = ref(1)
const total = ref(0)
const pageSize = ref(10)
const tableData = ref([])
const searchInfo = ref({})
// 重置
const onReset = () => {
  searchInfo.value = {}
  getTableData()
}

// 搜索
const onSubmit = () => {
  elSearchFormRef.value?.validate(async (valid) => {
    if (!valid) return
    page.value = 1
    getTableData()
  })
}

// 分页
const handleSizeChange = (val) => {
  pageSize.value = val
  getTableData()
}

// 修改页面容量
const handleCurrentChange = (val) => {
  page.value = val
  getTableData()
}

// 查询
const getTableData = async () => {
  const table = await getAgentUserList({ page: page.value, pageSize: pageSize.value, ...searchInfo.value })
  if (table.code === 0) {
    tableData.value = table.data.list
    total.value = table.data.total
    page.value = table.data.page
    pageSize.value = table.data.pageSize
  }
}

getTableData()

// ============== 表格控制部分结束 ===============

// 获取需要的字典 可能为空 按需保留
const setOptions = async () => {
}

// 获取需要的字典 可能为空 按需保留
setOptions()


// 多选数据
const multipleSelection = ref([])
// 多选
const handleSelectionChange = (val) => {
  multipleSelection.value = val
}

// 删除行
const deleteRow = (row) => {
  ElMessageBox.confirm('确定要删除吗?', '提示', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    type: 'warning'
  }).then(() => {
    deleteAgentUserFunc(row)
  })
}

// 多选删除
const onDelete = async () => {
  ElMessageBox.confirm('确定要删除吗?', '提示', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    type: 'warning'
  }).then(async () => {
    const IDs = []
    if (multipleSelection.value.length === 0) {
      ElMessage({
        type: 'warning',
        message: '请选择要删除的数据'
      })
      return
    }
    multipleSelection.value &&
      multipleSelection.value.map(item => {
        IDs.push(item.ID)
      })
    const res = await deleteAgentUserByIds({ IDs })
    if (res.code === 0) {
      ElMessage({
        type: 'success',
        message: '删除成功'
      })
      if (tableData.value.length === IDs.length && page.value > 1) {
        page.value--
      }
      getTableData()
    }
  })
}

// 行为控制标记（弹窗内部需要增还是改）
const type = ref('')

// 更新行
const updateAgentUserFunc = async (row) => {
  const res = await findAgentUser({ ID: row.ID })
  type.value = 'update'
  if (res.code === 0) {
    // 将 User.phone 复制到顶层 phone
    if (res.data.User && res.data.User.phone) {
      res.data.phone = res.data.User.phone
    }
    formData.value = res.data
    dialogFormVisible.value = true
  }
}


// 删除行
const deleteAgentUserFunc = async (row) => {
  const res = await deleteAgentUser({ ID: row.ID })
  if (res.code === 0) {
    ElMessage({
      type: 'success',
      message: '删除成功'
    })
    if (tableData.value.length === 1 && page.value > 1) {
      page.value--
    }
    getTableData()
  }
}

// 弹窗控制标记
const dialogFormVisible = ref(false)

// 打开弹窗
const openDialog = () => {
  type.value = 'create'
  dialogFormVisible.value = true
}

// 关闭弹窗
const closeDialog = () => {
  dialogFormVisible.value = false
  formData.value = {
    realname: '',
    idnum: '',
    recommendCode: '',
    commissionRate: undefined,
    userId: undefined,
    phone: '',
    password: '',
  }
}
// 弹窗确定
const enterDialog = async () => {
  btnLoading.value = true
  elFormRef.value?.validate(async (valid) => {
    if (!valid) return btnLoading.value = false
    let res
    switch (type.value) {
      case 'create':
        res = await createAgentUser(formData.value)
        break
      case 'update':
        const updateData = { ...formData.value }
        delete updateData.password  // 编辑时不提交密码字段
        res = await updateAgentUser(updateData)
        // res = await updateAgentUser(formData.value)
        break
      default:
        res = await createAgentUser(formData.value)
        break
    }
    btnLoading.value = false
    if (res.code === 0) {
      ElMessage({
        type: 'success',
        message: '创建/更改成功'
      })
      closeDialog()
      getTableData()
    }
  })
}

const detailForm = ref({})

// 查看详情控制标记
const detailShow = ref(false)


// 打开详情弹窗
const openDetailShow = () => {
  detailShow.value = true
}


// 打开详情
const getDetails = async (row) => {
  // 打开弹窗
  const res = await findAgentUser({ ID: row.ID })
  if (res.code === 0) {
     // 将 User.phone 复制到顶层 phone
    if (res.data.User && res.data.User.phone) {
      res.data.phone = res.data.User.phone
    }
    detailForm.value = res.data
    openDetailShow()
  }
}


// 关闭详情弹窗
const closeDetailShow = () => {
  detailShow.value = false
  detailForm.value = {}
}

// 修改密码
const changePasswordFunc = async (row) => {
  console.log("this is row", row)
  curUserId.value = row.userId // 保存当前客户ID
  pwd.value = '' // 清空密码输入
  pwdDialog.value = true // 打开修改密码弹窗
}

// 提交修改密码
const submitPwd = async () => {
  if (!pwd.value || pwd.value.length < 6) {
    ElMessage.error('请输入至少6位的新密码')
    return
  }

  const res = await resetPassword({
    ID: curUserId.value,
    password: pwd.value
  })
  console.log("this is res", res)

  if (res.code === 0) {
    ElMessage.success('修改密码成功')
    pwdDialog.value = false
    pwd.value = ''
  }
}


</script>

<style></style>
