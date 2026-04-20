<template>
  <div>
    <div class="gva-form-box">
      <el-form :model="formData" ref="elFormRef" label-position="right" :rules="rule" label-width="80px">
        <el-form-item label="姓名:" prop="realname">
          <el-input v-model="formData.realname" :clearable="true" placeholder="请输入姓名" />
        </el-form-item>
        <el-form-item label="手机号:" prop="phone">
          <el-input v-model="formData.phone" :clearable="true" placeholder="请输入手机号" />
        </el-form-item>
        <el-form-item label="密码:" prop="password">
          <el-input v-model="formData.password" :clearable="true" placeholder="请输入密码" />
        </el-form-item>
        <el-form-item label="身份证号:" prop="idnum">
          <el-input v-model="formData.idnum" :clearable="true" placeholder="请输入身份证号" />
        </el-form-item>
        <el-form-item label="推荐码:" prop="recommendCode">
          <el-input v-model="formData.recommendCode" :clearable="true" placeholder="请输入推荐码" />
        </el-form-item>
       
        <el-form-item>
          <el-button :loading="btnLoading" type="primary" @click="save">保存</el-button>
          <el-button type="primary" @click="back">返回</el-button>
        </el-form-item>
      </el-form>
    </div>
  </div>
</template>

<script setup>
import {
  getCustomerUserDataSource,
  createCustomerUser,
  updateCustomerUser,
  findCustomerUser
} from '@/api/bnbox/customerUser'

defineOptions({
  name: 'CustomerUserForm'
})

// 自动获取字典
import { getDictFunc } from '@/utils/format'
import { useRoute, useRouter } from "vue-router"
import { ElMessage } from 'element-plus'
import { ref, reactive } from 'vue'


const route = useRoute()
const router = useRouter()

// 提交按钮loading
const btnLoading = ref(false)

const type = ref('')
const formData = ref({
  realname: '',
  idnum: '',
  agentId: undefined,
})
// 验证规则
const rule = reactive({
  realname: [{
    required: true,
    message: '',
    trigger: ['input', 'blur'],
  }],
  idnum: [{
    required: true,
    message: '',
    trigger: ['input', 'blur'],
  }],
})

const elFormRef = ref()
const dataSource = ref([])
const getDataSourceFunc = async () => {
  const res = await getCustomerUserDataSource()
  if (res.code === 0) {
    dataSource.value = res.data
  }
}
getDataSourceFunc()

// 初始化方法
const init = async () => {
  // 建议通过url传参获取目标数据ID 调用 find方法进行查询数据操作 从而决定本页面是create还是update 以下为id作为url参数示例
  if (route.query.id) {
    const res = await findCustomerUser({ ID: route.query.id })
    if (res.code === 0) {
      formData.value = res.data
      type.value = 'update'
    }
  } else {
    type.value = 'create'
  }
}

init()
// 保存按钮
const save = async () => {
  btnLoading.value = true
  elFormRef.value?.validate(async (valid) => {
    if (!valid) return btnLoading.value = false
    let res
    switch (type.value) {
      case 'create':
        res = await createCustomerUser(formData.value)
        break
      case 'update':
        res = await updateCustomerUser(formData.value)
        break
      default:
        res = await createCustomerUser(formData.value)
        break
    }
    btnLoading.value = false
    if (res.code === 0) {
      ElMessage({
        type: 'success',
        message: '创建/更改成功'
      })
    }
  })
}

// 返回按钮
const back = () => {
  router.go(-1)
}

</script>

<style></style>
