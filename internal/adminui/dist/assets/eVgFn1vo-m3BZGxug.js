import{_ as d}from"./index.vue_vue_type_script_setup_true_lang-pZO037XL.js";import{a as c,c as i,T as u,k as e}from"./index-8YG7cjfz.js";const b={__name:"eVgFn1vo",setup(m){const n=e(`/**
 * 下载文件
 * @param data 二进制数据
 * @param name 文件名
 * @param type 文件类型
 */
export function download(data, name, type) {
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
`),l=e("javascript"),t=e(`/**
 * 下载文件
 * @param data 二进制数据
 * @param name 文件名
 */
export function download(data, name) {
  const blob = new Blob([data], { type: 'application/octet-stream' });
  const url = window.URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = url;
  a.download = name;
  a.style.display = 'none';
  document.body.appendChild(a);
  a.click();
  document.body.removeChild(a);
}
`),r=e("javascript");return(p,a)=>(c(),i("div",null,[u(d,{modelValue:n.value,"onUpdate:modelValue":a[0]||(a[0]=o=>n.value=o),language:l.value,original:t.value,"onUpdate:original":a[1]||(a[1]=o=>t.value=o),"original-language":r.value,diff:!0,style:{height:"460px"}},null,8,["modelValue","language","original","original-language"])]))}};export{b as default};
