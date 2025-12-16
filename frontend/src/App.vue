<script setup>
import { ref, reactive } from 'vue'
import { onMounted, onUnmounted } from 'vue'

import { ServiceManager, SystemService } from '../bindings/exman/service'
import { Service } from '../bindings/exman/model'
import { Events } from '@wailsio/runtime'
import { Dialog, MessagePlugin } from 'tdesign-vue-next'
const serviceList = ref([])

const autoStartEnabled = ref(false) // 新增：控制自启动功能是否启用

const operating = ref(false)

// 为每个服务项单独设置loading状态
const serviceLoadingStates = reactive({})

let unsubscribe

onMounted(async() => {
  // 获取服务列表
  await getServices()
  getAutoStartEnabled()
  // 自启动应用进行启动
  await autoStartServices()
 
  // 开启服务监控
  ServiceManager.StartMonitoring()
  // 监听服务列表变化事件
  unsubscribe = Events.On('OnServicesChange', () => {
    if (operating.value) return
    getServices()
  })
})

onUnmounted(() => {
  // 清理事件监听器
  if (unsubscribe) {
    unsubscribe()
  }
  
  // 停止服务监控
  ServiceManager.StopMonitoring()
})

const getAutoStartEnabled = async () => {
  try {
    const enabled = await SystemService.CheckAutoStart()
    autoStartEnabled.value = enabled
  } catch (error) {
    MessagePlugin.error('获取自启动功能状态失败')
  }
}


const autoStartServices = async () => {
  operating.value = true
  await serviceList.value.forEach((service) => {
    console.log(service, 'service')
    if (service.auto_start && service.status === 'stopped') {
        toggleServiceStatus(service.id)
    }
  })
  operating.value = false
}

const getServices = async () => {
  try {
    const services = await ServiceManager.GetServices();
    serviceList.value = services
  } catch (error) {
    MessagePlugin.error('获取服务列表失败')
  }
}

// 控制添加服务弹窗的显示状态
const showAddServiceDialog = ref(false)

// 添加服务表单数据
const newService = ref({
  name: '',
  path: '',
  arguments: '',
  description: ''
})

// 定义按钮点击事件处理函数
const handleAddService = () => {
  // 显示添加服务弹窗
  showAddServiceDialog.value = true
}

const handleStartAll = () => {
  console.log('全部启动按钮被点击')
  for (const service of serviceList.value) {
    if (service.status === 'stopped') {
      toggleServiceStatus(service.id)
    }
  }
}

const handleStopAll = () => {
  console.log('全部停止按钮被点击')
  for (const service of serviceList.value) {
    if (service.status === 'running') {
      toggleServiceStatus(service.id)
    }
  }
}

const handleRestartAll = () => {
  console.log('全部重启按钮被点击')
  for (const service of serviceList.value) {
    restartService(service.id)
  }
}

// 新增：切换自启动功能
const toggleAutoStartFeature = async (value) => {
  try {
    await SystemService.SetAutoStart(value)
    autoStartEnabled.value = value
    // 可以在这里调用后端API保存设置到配置文件或注册表
    // 例如: await SystemService.SetAutoStartFeature(value) 
    MessagePlugin.success(`自启动功能已${value ? '启用' : '禁用'}`)
  } catch (error) {
    MessagePlugin.error('设置自启动功能失败,ERROR=' + error)
    // 如果设置失败，回滚开关状态
    autoStartEnabled.value = !value
  }
}

const columns = [
  { colKey: 'serial-number', title: '序号', width: 80 },
  { colKey: 'name', title: '服务名称', width: 120 },
  { colKey: 'path', title: '路径', width: 150 },
  { colKey: 'arguments', title: '启动参数', width: 150 },  
  { colKey: 'status', title: '状态', width: 100 }, 
  { colKey: 'auto_start', title: '自启动', width: 100 }, 
  { colKey: 'operation', title: '操作', width: 150 }      
]

// 处理服务状态切换
const toggleServiceStatus = async (serviceId) => {
  try { 
    // 设置特定服务的loading状态 
    serviceLoadingStates[serviceId] = true
    operating.value = true
    
    const service = await ServiceManager.GetService(serviceId);
    if (service.status == 'running') {
      await ServiceManager.StopService(service.id);
      await getServices()
      MessagePlugin.success(`服务${service.name}停止成功`)
    }  else {
      await ServiceManager.StartService(service.id);
      await getServices()
      MessagePlugin.success(`服务${service.name}启动成功`)
    }
  } catch (error) {
    MessagePlugin.error('操作失败:',error)
    return
  } finally {
    // 清除特定服务的loading状态
    serviceLoadingStates[serviceId] = false
    operating.value = false
  }
}

// 重启服务
const restartService = async (serviceId) => {
  try {
    // 设置特定服务的loading状态
    serviceLoadingStates[serviceId] = true
    operating.value = true
    
    const service = await ServiceManager.GetService(serviceId);
    if (service.status == 'running') {
      // 先停止服务
      await ServiceManager.StopService(service.id);
      await getServices()
      // 睡眠1s
      await new Promise(resolve => setTimeout(resolve, 1000));
      await ServiceManager.StartService(service.id);
      await getServices()
      MessagePlugin.success(`服务${service.name}重启成功`)
    } else {
      // 直接启动服务
      await ServiceManager.StartService(service.id);
      await getServices()
      MessagePlugin.success(`服务${service.name}启动成功`) // 启动成功
    }
  } catch (error) {
    MessagePlugin.error("重启失败:", error)
  } finally {
    // 清除特定服务的loading状态
    serviceLoadingStates[serviceId] = false
    operating.value = false
  }
}

const toggleServiceAutoStart = async (serviceId) => {
  try {

    const service = await ServiceManager.GetService(serviceId);
    let auto = !service.auto_start
    await ServiceManager.ServiceSetAutoStart(service.id, auto)
    await getServices()
    MessagePlugin.success(`服务${service.name}的自启动设置已更新`)
  } catch (error) {
    MessagePlugin.error('操作失败:', error)
  }
}

// 关闭添加服务弹窗
const closeAddServiceDialog = () => {
  showAddServiceDialog.value = false
  // 重置表单数据
  newService.value = {
    name: '',
    path: '',
    arguments: '',
    description: ''
  }
}

// 提交添加服务表单
const submitAddService = () => {
  if (!newService.value.name || !newService.value.path) {
    MessagePlugin.error('请填写完整的服务信息')
    return
  }
  console.log(`添加服务: ${newService.value.name}`)
  // 添加新服务
  const serviceToAdd = new Service({
    name: newService.value.name,
    path: newService.value.path,
    arguments: newService.value.arguments,
    description: newService.value.description
  })

  ServiceManager.AddService(serviceToAdd).then(result => {
    MessagePlugin.success('添加服务成功')
    // 更新列表
    getServices()
    // 关闭弹窗并重置表单
    closeAddServiceDialog()
  }).catch(error => {
    MessagePlugin.error('添加服务失败')
  })
} 

// 删除服务
const submitDeleteService = async (id) => {
  try {
    // 设置特定服务的loading状态
    serviceLoadingStates[id] = true
    operating.value = true
    
    console.log(`删除服务: ${id}`)
    await ServiceManager.RemoveService(id)
    MessagePlugin.success('删除服务成功')
    getServices()
  } catch (error) {
    MessagePlugin.error('删除服务失败')
  } finally {
    // 清除特定服务的loading状态
    serviceLoadingStates[id] = false
    operating.value = false
  }
}

// 选择文件路径
const selectFilePath = async () => {
  try {
    // 调用后端文件选择对话框
    const result = await SystemService.SelectFile();
    if (result) {
      newService.value.path = result;
    }
  } catch (error) {
  }
}
</script>

<template>
  <div id="app">
    <!-- 标题栏 -->
    <div class="header">
      <h1>服务管理面板</h1>
    </div>

    <!-- 按钮组 -->
    <div class="button-group">
      <t-button theme="primary" @click="handleAddService">添加服务</t-button>
      <t-button theme="success" @click="handleStartAll">全部启动</t-button>
      <t-button theme="danger" @click="handleStopAll">全部停止</t-button>
      <t-button theme="warning" @click="handleRestartAll">全部重启</t-button>
      <t-checkbox v-model="autoStartEnabled" @change="toggleAutoStartFeature">自启动</t-checkbox>
    </div>

    <!-- 服务列表 -->
    <div class="content">
      <t-table style="height: 100%;" height="100%" maxHeight="100%" table-layout="fixed" :data="serviceList"
        :columns="columns" row-key="id" resizable>
        <template #status="{ row }">
          <t-switch :loading="serviceLoadingStates[row.id] || false" :value="row.status === 'running'" size="large" @change="() => toggleServiceStatus(row.id)"></t-switch>
        </template>
        <template #auto_start="{ row }">
          <t-switch :value="row.auto_start" size="large" @change="() => toggleServiceAutoStart(row.id)"></t-switch>
        </template>
        <template #operation="{ row }">
          <t-space style="display: flex; align-items: center;">
            <t-button  theme="default" size="small" @click="() => restartService(row.id)">重启</t-button>
            <t-popconfirm theme="danger" size="small" content="是否确定删除?" :on-confirm="() => submitDeleteService(row.id)">
              <t-button theme="danger" size="small">删除</t-button>
            </t-popconfirm>
          </t-space>
        </template>
      </t-table>
    </div>

    <!-- 添加服务弹窗 -->
    <t-dialog v-model:visible="showAddServiceDialog" header="添加服务" :on-close="closeAddServiceDialog"
      :on-confirm="submitAddService">
      <t-form>
        <t-form-item label="服务名称" name="name">
          <t-input v-model="newService.name" placeholder="请输入服务名称" />
        </t-form-item>
        <t-form-item label="服务路径" name="path">
          <t-input v-model="newService.path" placeholder="请输入服务路径">
            <template #suffix>
              <t-button size="small" variant="outline" @click="selectFilePath">选择文件</t-button>
            </template>
          </t-input>
        </t-form-item>
        <t-form-item label="启动参数" name="arguments">
          <t-input v-model="newService.arguments" placeholder="请输入启动参数（可选）" />
        </t-form-item>
      </t-form>
    </t-dialog>
  </div>
</template>

<style scoped>
#app {
  width: 100vw;
  height: 100vh;
  display: flex;
  flex-direction: column;
  justify-content: flex-start;
  align-items: center;
  padding: 0;
  margin: 0;
}

.header {
  width: 100%;
  background-color: #f5f5f5;
  box-shadow: 0 2px 5px rgba(0, 0, 0, 0.1);
  text-align: center;
  line-height: 60px;
  height: 60px;
}

.header h1 {
  margin: 0;
  font-size: 24px;
  color: #333;
}

.button-group {
  width: 100%;
  height: 60px;
  padding: 10px;
  display: flex;
  justify-content: center;
  align-items: center;
  gap: 15px;
  flex-wrap: wrap;
  box-sizing: border-box;
  background-color: #fff;
  border-bottom: 1px solid #eee;
}

.content {
  width: 100%;
  height: calc(100% - 120px);
}

.status-active {
  color: green;
  font-weight: bold;
}

.status-inactive {
  color: red;
}

.refresh-icon::before {
  content: '↻';
}
</style>
