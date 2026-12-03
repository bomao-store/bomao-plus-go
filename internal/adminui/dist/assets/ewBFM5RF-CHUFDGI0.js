import{_ as r}from"./index.vue_vue_type_script_setup_true_lang-DvlvK-EU.js";import{F as c,a as s,c as u,T as t,aa as p,w as d,J as i,k as m}from"./index-CDYWfsK0.js";const v={style:{padding:"16px 16px 0 16px"}},k={__name:"ewBFM5RF",setup(y){const a=m(`/**
* 下载文件
* @param data 二进制数据
* @param name 文件名
* @param type 文件类型
*/
export function download(
    data: Blob | ArrayBuffer | string,
    name: string,
    type?: string
) {
    const blob = new Blob([data], { type: type || 'application/octet-stream' });
    const url = window.URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = name;
    a.style.display = 'none';
    document.body.appendChild(a);
    a.click();
    document.body.removeChild(a);
    URL.revokeObjectURL(url);
}
`),o=()=>{a.value=`/**
* 深度克隆
* @param value 对象
*/
export function cloneDeep(value?: any) {
    const cache = new WeakMap();
    const clone = (value?: any) => {
        if (typeof value !== 'object' || value == null) {
            return value;
        }
        if (cache.has(value)) {
            return cache.get(value);
        }
        const result = Array.isArray(value) ? [] : {};
        cache.set(value, result);
        for (const key of Reflect.ownKeys(value)) {
            result[key] = clone(value[key]);
        }
        return result;
    };
    return clone(value);
}
`};return(f,e)=>{const n=c("el-button");return s(),u("div",null,[t(r,{modelValue:a.value,"onUpdate:modelValue":e[0]||(e[0]=l=>a.value=l),language:"typescript",style:{height:"460px"}},null,8,["modelValue"]),p("div",v,[t(n,{onClick:o},{default:d(()=>[...e[1]||(e[1]=[i("修改内容",-1)])]),_:1})])])}}};export{k as default};
