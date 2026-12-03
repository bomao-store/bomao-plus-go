import{d as k,F as s,a as f,b as h,w as a,aa as g,T as t,J as x,k as _,D as O,M as W,c as M,h as A,e as S,e6 as L,e0 as R,e1 as D,e7 as V,_ as P}from"./index-CDYWfsK0.js";import{D as B}from"./index-Dh4w_KHQ.js";import{H as N}from"./plugin-xkPERfVq.js";import{A as E,L as H,M as U}from"./lyric-CJ9BraXF.js";const F={style:{"margin-bottom":"16px"}},C="https://s1.pstatp.com/cdn/expire-1-M/byted-player-videos/1.0.0/xgplayer-demo.mp4",I="https://imgcache.qq.com/open_proj/proj_qcloud_v2/gateway/solution/general-video/css/img/scene/1.png",J="https://tianyu.v.netease.com/2024/0617/745cbbaa15464f6c191a10a4c7fb9a30.mp4",K="https://imgcache.qq.com/open_proj/proj_qcloud_v2/gateway/solution/general-video/css/img/scene/6.png",Y=k({__name:"demo-basic",setup(z){const r=_({lang:"zh-cn",fluid:!0,url:C,poster:I,playbackRate:[.5,1,1.5,2],pip:!0,volume:1,autoplay:!1});let o;const l=e=>{o=e},c=()=>{o&&o.paused&&o.play()},d=()=>{o&&o.pause()},n=()=>{o&&o.replay()},u=()=>{r.value={...r.value,url:r.value.url==C?J:C,poster:r.value.url==C?K:I,autoplay:!0}};return(e,i)=>{const p=s("el-button"),v=s("ele-xg-player"),b=s("ele-card");return f(),h(b,{bordered:"",header:"基础演示"},{default:a(()=>[g("div",F,[t(p,{type:"primary",class:"ele-btn-icon",onClick:c},{default:a(()=>[...i[0]||(i[0]=[x(" 播放 ",-1)])]),_:1}),t(p,{type:"primary",class:"ele-btn-icon",onClick:d},{default:a(()=>[...i[1]||(i[1]=[x(" 暂停 ",-1)])]),_:1}),t(p,{type:"primary",class:"ele-btn-icon",onClick:n},{default:a(()=>[...i[2]||(i[2]=[x(" 重新播放 ",-1)])]),_:1}),t(p,{type:"primary",class:"ele-btn-icon",onClick:u},{default:a(()=>[...i[3]||(i[3]=[x(" 切换视频源 ",-1)])]),_:1})]),t(v,{config:r.value,onPlayer:l},null,8,["config"])]),_:1})}}}),G=k({__name:"demo-danmu",setup(z){const r=O({lang:"zh-cn",fluid:!0,volume:1,url:"https://tianyu.v.netease.com/2024/0617/745cbbaa15464f6c191a10a4c7fb9a30.mp4",poster:"https://imgcache.qq.com/open_proj/proj_qcloud_v2/gateway/solution/general-video/css/img/scene/6.png",plugins:[B],danmu:{comments:[{id:"1",start:2500,txt:"空降",duration:15e3,color:!0,style:{color:"#ffcd08",fontSize:"20px"}},{id:"2",start:3500,txt:"空降",duration:15e3,color:!0,style:{color:"#ffcd08",fontSize:"20px"}},{id:"3",start:4500,txt:"简直碉堡了",duration:15e3,color:!0,style:{color:"#ffcd08",fontSize:"20px"}},{id:"4",start:5e3,txt:"弹幕护体",duration:15e3,color:!0,style:{color:"#ffcd08",fontSize:"20px"}},{id:"5",start:6500,txt:"前方高能",duration:15e3,color:!0,style:{color:"#ffcd08",fontSize:"20px"}},{id:"6",start:9e3,txt:"弹幕护体",duration:15e3,color:!0,style:{color:"#ffcd08",fontSize:"20px"}},{id:"7",start:11e3,txt:"666666666",duration:15e3,color:!0,style:{color:"#ffcd08",fontSize:"20px"}},{id:"8",start:12500,txt:"简直碉堡了",duration:15e3,color:!0,style:{color:"#ffcd08",fontSize:"20px"}},{id:"9",start:15500,txt:"弹幕护体",duration:15e3,color:!0,style:{color:"#ffcd08",fontSize:"20px"}},{id:"10",start:16500,txt:"666666666",duration:15e3,color:!0,style:{color:"#ffcd08",fontSize:"20px"}},{id:"11",start:18e3,txt:"画面太美不敢看",duration:15e3,color:!0,style:{color:"#ffcd08",fontSize:"20px"}},{id:"12",start:20500,txt:"666666666",duration:15e3,color:!0,style:{color:"#ffcd08",fontSize:"20px"}},{id:"13",start:22e3,txt:"画面太美不敢看",duration:15e3,color:!0,style:{color:"#ffcd08",fontSize:"20px"}},{id:"14",start:25500,txt:"666666666",duration:15e3,color:!0,style:{color:"#ffcd08",fontSize:"20px"}},{id:"15",start:26e3,txt:"前方高能666",duration:15e3,color:!0,style:{color:"#ffcd08",fontSize:"20px"}}]}}),o=_(!1),l=_("");let c;const d=u=>{c=u,c.on("play",()=>{o.value=!0})},n=()=>{if(!c)return;if(!l.value){W.error({message:"请输入弹幕内容",plain:!0});return}c.getPlugin("danmu").sendComment({id:Date.now(),duration:15e3,color:!0,start:c.currentTime*1e3,txt:l.value,style:{color:"#fa1f41",fontSize:"20px",border:"solid 1px #fa1f41"}}),l.value=""};return(u,e)=>{const i=s("el-input"),p=s("el-button"),v=s("el-space"),b=s("ele-xg-player"),m=s("ele-card");return f(),h(m,{bordered:"",header:"显示弹幕"},{default:a(()=>[t(v,{style:{"margin-bottom":"16px"}},{default:a(()=>[t(i,{style:{width:"160px"},modelValue:l.value,"onUpdate:modelValue":e[0]||(e[0]=y=>l.value=y),placeholder:"请输入弹幕内容",disabled:!o.value},null,8,["modelValue","disabled"]),t(p,{type:"primary",disabled:!o.value,class:"ele-btn-icon",onClick:n},{default:a(()=>[...e[1]||(e[1]=[x(" 发射 ",-1)])]),_:1},8,["disabled"])]),_:1}),t(b,{config:r,onPlayer:d},null,8,["config"])]),_:1})}}}),Q={style:{"margin-bottom":"16px"}},q="https://ali-m-l.cztv.com/channels/lantian/channel001/1080p.m3u8",T="https://imgcache.qq.com/open_proj/proj_qcloud_v2/gateway/solution/general-video/css/img/scene/6.png",X="https://ali-m-l.cztv.com/channels/lantian/channel008/1080p.m3u8",Z="https://imgcache.qq.com/open_proj/proj_qcloud_v2/gateway/solution/general-video/css/img/scene/1.png",ee=k({__name:"demo-live",setup(z){const r=_({lang:"zh-cn",fluid:!0,url:q,poster:T,pip:!0,volume:1,autoplay:!1,isLive:!0,ignores:["progress","time","playbackrate"],plugins:[N],hls:{retryCount:3,retryDelay:1e3,loadTimeout:1e4}});let o;const l=u=>{o=u},c=()=>{o&&o.paused&&o.play()},d=()=>{o&&o.pause()},n=()=>{r.value={...r.value,url:r.value.url==q?X:q,poster:r.value.url==q?Z:T,autoplay:!0}};return(u,e)=>{const i=s("el-button"),p=s("ele-xg-player"),v=s("ele-card");return f(),h(v,{bordered:"",header:"直播功能功能演示"},{default:a(()=>[g("div",Q,[t(i,{type:"primary",class:"ele-btn-icon",onClick:c},{default:a(()=>[...e[0]||(e[0]=[x(" 播放 ",-1)])]),_:1}),t(i,{type:"primary",class:"ele-btn-icon",onClick:d},{default:a(()=>[...e[1]||(e[1]=[x(" 暂停 ",-1)])]),_:1}),t(i,{type:"primary",class:"ele-btn-icon",onClick:n},{default:a(()=>[...e[2]||(e[2]=[x(" 切换视频源 ",-1)])]),_:1})]),t(p,{config:r.value,onPlayer:l},null,8,["config"])]),_:1})}}}),oe={class:"demo-music-wrap"},te={class:"music-wrapper"},ae={class:"music-footer"},le={class:"music-controls"},ne=k({__name:"demo-music",setup(z){const r=[{vid:"000001",lrc:`[00:00.00] 脆弱一分钟
[00:00.00] 作曲 : 林家谦
[00:00.00] 作词 : 徐世珍/吴辉福
[00:00.000]编曲：林家谦
[00:00.000]时钟不要走
[00:04.220]让我脆弱一分钟
[00:07.440]要多久才能习惯被放手
[00:15.800]马克杯空了 暖暖的温热
[00:22.660]却还在我手中停留
[00:27.960]
[00:29.790]勇气不要走
[00:32.200]给我理由再冲动
[00:35.690]去相信爱情 就算还在痛
[00:43.960]如果我不说不会有人懂
[00:50.720]失去你我有多寂寞
[00:55.610]还是愿意
[00:57.580]付出一切仅仅为了一个好梦
[01:03.980]梦里有人真心爱我 陪我快乐也陪我沉默
[01:11.260]没有无缘无故的痛承受越多越成熟
[01:18.630]能让你拥抱更好的我
[01:25.030] 谁也不要走
[01:28.270]应该是一种奢求
[01:31.900]可是我只想 握紧你的手
[01:39.780]我宁愿等候 也不愿错过
[01:46.630]你对我微笑的时候
[01:56.780]
[02:18.910]还是愿意
[02:21.320]用尽全力仅仅为了一个以后
[02:27.870]哪怕生命并不温柔哪怕被幸福一再反驳
[02:34.870]也要相信伤痕累累 其实只是在琢磨
[02:42.070]能让你为之一亮 的我
[02:53.910]
[02:56.350]制作人：林宥嘉
[02:57.750]制作助理：张婕汝
[02:59.010]录音师：陈文骏、叶育轩
[03:00.410]录音室：白金录音室
[03:01.740]混音师：SimonLi @ nOiz
[03:03.000]OP: Terence Lam Production & Co. (Warner/Chappell Music, HK Ltd.)
[03:04.050]SP: Warner/Chappell Music Taiwan Ltd.
[03:04.910]OP：Universal Ms Publ Ltd Taiwan
`},{vid:"000002",lrc:`[00:00.000]Westlife-My Love
[00:08.800]An empty street
[00:10.510]An empty house
[00:12.200]A hole inside my heart
[00:15.470]I am all alone
[00:17.270]The rooms are getting smaller
[00:22.440]I wonder how
[00:23.850]I wonder why
[00:25.460]I wonder where they are
[00:28.870]The days we had
[00:30.500]The songs we sang together
[00:33.320]Oh yeah
[00:35.480]And oh my love
[00:38.710]I am holding on forever
[00:42.200]Reaching for a love that seems so far
[00:48.070]So i say a little prayer
[00:51.100]And hope my dreams will take me there
[00:54.520]Where the skies are blue to see you once again, my love
[01:01.230]Over seas and coast to coast
[01:04.430]To find a place i love the most
[01:07.830]Where the fields are green to see you once again, my love
[01:18.730]I try to read
[01:20.210]I go to work
[01:21.900]I am laughing with my friends
[01:25.180]But i cannot stop to keep myself from thinking
[01:29.710]Oh no I wonder how
[01:33.420]I wonder why
[01:34.960]I wonder where they are
[01:38.470]The days we had
[01:40.150]The songs we sang together
[01:42.900]Oh yeah And oh my love
[01:48.300]I am holding on forever
[01:51.760]Reaching for a love that seems so far Mark:
[01:58.070]So i say a little prayer
[02:01.400]And hope my dreams will take me there
[02:04.800]Where the skies are blue to see you once again, my love
[02:11.400]Over seas and coast to coast
[02:14.720]To find a place i love the most
[02:18.080]Where the fields are green to see you once again, my love
[02:24.040]To hold you in my arms
[02:27.290]To promise you my love
[02:30.610]To tell you from the heart
[02:33.870]You are all i am thinking of
[02:45.460]I am reaching for a love that seems so far
[02:51.940]So i say a little prayer
[02:54.820]And hope my dreams will take me there
[02:58.080]Where the skies are blue to see you once again, my love
[03:04.700]Over seas and coast to coast
[03:07.980]To find a place i love the most
[03:11.520]Where the fields are green to see you once again,my love
[03:19.000]Where the fields are green to see you once again,my love
[03:31.580]Over seas and coast to coast
[03:34.670]To find a place i love the most
[03:38.110]Where the fields are green to see you once again,my love
[03:19.020]say a little prayer
[03:22.300]dreams will take me there
[03:24.770]Where the skies are blue to see you once again
`}],o=[{vid:"000001",src:"//sf1-cdn-tos.huoshanstatic.com/obj/media-fe/xgplayer_doc_video/music/audio.mp3",poster:"https://imgcache.qq.com/open_proj/proj_qcloud_v2/gateway/solution/general-video/css/img/scene/1.png"},{vid:"000002",src:"//sf1-cdn-tos.huoshanstatic.com/obj/media-fe/xgplayer_doc_video/music/audio-en.mp3",poster:"https://imgcache.qq.com/open_proj/proj_qcloud_v2/gateway/solution/general-video/css/img/scene/6.png"}],l=_({url:o[0].src,volume:1,height:54,width:"100%",autoplay:!1,mediaType:"audio",marginControls:!0,controls:{initShow:!0,mode:"flex"},ignores:["play","mobile","playbackrate","musicbackward","musicforward","musiccover","musicmeta","musicnext","musicprev"],presets:["default",U],videoConfig:{crossOrigin:"anonymous"}}),c=_(null),d=_(null),n=_(o[0]),u=_(!1),e={player:null,analyze:null},i=m=>{e.player=m,e.player.crossOrigin="anonymous",e.player.on("pause",()=>{u.value=!1}),e.player.on("ended",()=>{u.value=!1,v()}),e.player.on("play",()=>{u.value=!0,!e.analyze&&c.value&&(e.analyze=new E(e.player,c.value,{stroke:1,mode:"vertLines",bgColor:"rgba(0, 0, 0, 0)"}))});const y=new H([r.find(w=>w.vid==n.value.vid)?.lrc],d.value);y.bind(e.player),y.show()},p=()=>{e.player&&(e.player.paused?e.player.play():e.player.pause())},v=()=>{const m=o.findIndex(y=>y.vid===n.value.vid);m===o.length-1?n.value=o[0]:n.value=o[m+1],e.analyze&&(e.analyze.stop(),e.analyze=null),l.value={...l.value,url:n.value.src,autoplay:!0}},b=()=>{const m=o.findIndex(y=>y.vid===n.value.vid);m===0?n.value=o[o.length-1]:n.value=o[m-1],e.analyze&&(e.analyze.stop(),e.analyze=null),l.value={...l.value,url:n.value.src,autoplay:!0}};return(m,y)=>{const w=s("el-icon"),j=s("ele-xg-player"),$=s("ele-card");return f(),h($,{bordered:"",header:"音乐播放功能演示"},{default:a(()=>[g("div",oe,[g("div",te,[(f(),M("div",{key:n.value.vid,class:"music-body",style:A({backgroundImage:`url('${n.value.poster}')`})},[g("div",{ref_key:"lrcRef",ref:d,class:"lrc-wrap",style:{height:"100%"}},null,512),g("canvas",{ref_key:"analyzeRef",ref:c,class:"analyze-wrap"},null,512)],4)),g("div",ae,[g("div",le,[t(w,null,{default:a(()=>[t(S(L),{onClick:b})]),_:1}),t(w,{onClick:p},{default:a(()=>[u.value?(f(),h(S(R),{key:0,style:{transform:"scale(1.4)"}})):(f(),h(S(D),{key:1,style:{transform:"scale(1.4)"}}))]),_:1}),t(w,null,{default:a(()=>[t(S(V),{onClick:v})]),_:1})]),(f(),h(j,{key:n.value.vid,config:l.value,onPlayer:i,style:{flex:"1",overflow:"visible"}},null,8,["config"]))])])])]),_:1})}}}),se=P(ne,[["__scopeId","data-v-b5dda4a5"]]),re=k({name:"ExtensionPlayer",__name:"index",setup(z){return(r,o)=>{const l=s("el-col"),c=s("el-row"),d=s("ele-page");return f(),h(d,null,{default:a(()=>[t(c,{gutter:16},{default:a(()=>[t(l,{md:12,sm:24,xs:24},{default:a(()=>[t(Y)]),_:1}),t(l,{md:12,sm:24,xs:24},{default:a(()=>[t(G)]),_:1})]),_:1}),t(c,{gutter:16,class:"demo-player-music-wrap"},{default:a(()=>[t(l,{md:12,sm:24,xs:24},{default:a(()=>[t(ee)]),_:1}),t(l,{md:12,sm:24,xs:24},{default:a(()=>[t(se)]),_:1})]),_:1})]),_:1})}}}),pe=P(re,[["__scopeId","data-v-68f12940"]]);export{pe as default};
