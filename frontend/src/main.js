import { createApp } from 'vue'
import App from './App.vue'
import TDesign from 'tdesign-vue-next'
import { 
    Button as TButton ,
    Checkbox as TCheckbox ,
    Table as TTable,
    Switch as TSwitch ,
    Popconfirm as TPopconfirm ,
    Dialog as TDialog ,
    Form as TForm ,
    FormItem as TFormItem ,
    Input as TInput ,
    Space as TSpace 
} from 'tdesign-vue-next';
import 'tdesign-vue-next/es/style/index.css'

const app = createApp(App)
// app.use(TDesign)
app.use(TButton)
app.use(TCheckbox)
app.use(TTable)
app.use(TSwitch)
app.use(TSpace)
app.use(TPopconfirm)
app.use(TDialog)
app.use(TForm)
app.use(TFormItem)
app.use(TInput)
app.mount('#app')