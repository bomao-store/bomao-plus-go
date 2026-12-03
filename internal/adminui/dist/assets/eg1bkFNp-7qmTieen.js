import{z as s,o as d,a as p,c,bw as l,k as m}from"./index-CDYWfsK0.js";const x={__name:"eg1bkFNp",setup(f){const i=m(null);let n;const t=()=>{l.load({key:void 0,version:"2.0",plugins:["AMap.InfoWindow","AMap.Marker"]}).then(e=>{n=new e.Map(i.value,{zoom:13,center:[114.346084,30.511215]});const o=new e.InfoWindow({content:`
                    <div style="color: #333;">
                        <div style="padding: 5px;font-size: 16px;">武汉易云智科技有限公司</div>
                        <div style="padding: 0 5px;">地址：湖北省武汉市洪山区雄楚大道222号</div>
                        <div style="padding: 0 5px;">电话：020-123456789</div>
                    </div>
                    <a style="padding: 8px 5px 0;text-decoration: none;display: inline-block;color: #1677ff;"
                       href="//uri.amap.com/marker?position=114.346084,30.511215&name=武汉易云智科技有限公司"
                       target="_blank">到这里去→
                    </a>
                    `});o.open(n,[114.346084,30.511215]);const r=new e.Icon({size:new e.Size(25,34),image:"//a.amap.com/jsapi_demos/static/demo-center/icons/poi-marker-red.png",imageSize:new e.Size(25,34)}),a=new e.Marker({icon:r,position:[114.346084,30.511215],offset:new e.Pixel(-12,-28)});a.setMap(n),a.on("click",()=>{o.open(n)})}).catch(e=>{console.error(e)})};return s(()=>{t()}),d(()=>{n&&n.destroy()}),(e,o)=>(p(),c("div",{ref_key:"mapRef",ref:i,style:{height:"300px","max-width":"800px"}},null,512))}};export{x as default};
