import{_ as o}from"./index.vue_vue_type_script_setup_true_lang-BA-EPIsY.js";import{a as l,c as s,T as r,k as i}from"./index-C_Ep6QBZ.js";const m={__name:"exv2RL1c",setup(c){const t={contextmenu:!1,minimap:{enabled:!1},suggest:{enabled:!1},inlineSuggest:{enabled:!1},quickSuggestions:!1,parameterHints:{enabled:!1},autoClosingBrackets:"never",autoClosingQuotes:"never",formatOnType:!1,formatOnPaste:!1,codeLens:!1,lightbulb:{enabled:"off"},snippetSuggestions:"none",wordBasedSuggestions:"off",selectionHighlight:!1,occurrencesHighlight:"off",matchBrackets:"never",hover:{enabled:!1}},e=i(`/**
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
`);return(d,a)=>(l(),s("div",null,[r(o,{modelValue:e.value,"onUpdate:modelValue":a[0]||(a[0]=n=>e.value=n),language:"typescript",config:t,style:{height:"460px"}},null,8,["modelValue"])]))}};export{m as default};
