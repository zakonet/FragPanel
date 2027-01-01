import{$n as e,$r as v,A as te,Bt as T,C as i,Dr as a,Gr as o,Hn as s,Ht as c,In as l,Ir as u,Jr as A,Kt as f,Lr as p,N,O,On as g,P,Qn as t,Qr as q,Rt as b,Sr as x,Ur as S,Vr as ee,Xn as n,Xr as C,Y,Yn as r,Zn as E,_ as ne,_r as D,_t as h,at as k,d,dn as j,dr as M,er as m,gr as _,hn as re,hr as F,jn as I,k as ie,lt as L,mr as R,n as z,ot,p as B,pn as V,qr as H,qt as U,vr as W,wr as G,xr as K,y,zn as oe}from"./index-CKWUv5ik.js";import{n as se}from"./CheckboxGroup-DXc9bA4A.js";import{n as ce,t as J}from"./DescriptionsItem-BUYyb-xg.js";import{n as le,t as w}from"./FormItem-DZarvugg.js";import{t as X}from"./Input-BifuJMRH.js";import{n as ue}from"./Switch-DRj3PFh_.js";import{a as de}from"./Select-DBw9aPuI.js";import{i as et,n as Z,r as tt,t as nt}from"./SetupFields-up1AJ0uC.js";import{t as rt}from"./SteamCmdCard-C65Q-snK.js";var it=n(`steps`,`
 width: 100%;
 display: flex;
`,[n(`step`,`
 position: relative;
 display: flex;
 flex: 1;
 `,[t(`disabled`,`cursor: not-allowed`),t(`clickable`,`
 cursor: pointer;
 `),r(`&:last-child`,[n(`step-splitor`,`display: none;`)])]),n(`step-splitor`,`
 background-color: var(--n-splitor-color);
 margin-top: calc(var(--n-step-header-font-size) / 2);
 height: 1px;
 flex: 1;
 align-self: flex-start;
 margin-left: 12px;
 margin-right: 12px;
 transition:
 color .3s var(--n-bezier),
 background-color .3s var(--n-bezier);
 `),n(`step-content`,`flex: 1;`,[n(`step-content-header`,`
 color: var(--n-header-text-color);
 margin-top: calc(var(--n-indicator-size) / 2 - var(--n-step-header-font-size) / 2);
 line-height: var(--n-step-header-font-size);
 font-size: var(--n-step-header-font-size);
 position: relative;
 display: flex;
 font-weight: var(--n-step-header-font-weight);
 margin-left: 9px;
 transition:
 color .3s var(--n-bezier),
 background-color .3s var(--n-bezier);
 `,[E(`title`,`
 white-space: nowrap;
 flex: 0;
 `)]),E(`description`,`
 color: var(--n-description-text-color);
 margin-top: 12px;
 margin-left: 9px;
 transition:
 color .3s var(--n-bezier),
 background-color .3s var(--n-bezier);
 `)]),n(`step-indicator`,`
 background-color: var(--n-indicator-color);
 box-shadow: 0 0 0 1px var(--n-indicator-border-color);
 height: var(--n-indicator-size);
 width: var(--n-indicator-size);
 border-radius: 50%;
 display: flex;
 align-items: center;
 justify-content: center;
 transition:
 background-color .3s var(--n-bezier),
 box-shadow .3s var(--n-bezier);
 `,[n(`step-indicator-slot`,`
 position: relative;
 width: var(--n-indicator-icon-size);
 height: var(--n-indicator-icon-size);
 font-size: var(--n-indicator-icon-size);
 line-height: var(--n-indicator-icon-size);
 `,[E(`index`,`
 display: inline-block;
 text-align: center;
 position: absolute;
 left: 0;
 top: 0;
 white-space: nowrap;
 font-size: var(--n-indicator-index-font-size);
 width: var(--n-indicator-icon-size);
 height: var(--n-indicator-icon-size);
 line-height: var(--n-indicator-icon-size);
 color: var(--n-indicator-text-color);
 transition: color .3s var(--n-bezier);
 `,[k()]),n(`icon`,`
 color: var(--n-indicator-text-color);
 transition: color .3s var(--n-bezier);
 `,[k()]),n(`base-icon`,`
 color: var(--n-indicator-text-color);
 transition: color .3s var(--n-bezier);
 `,[k()])])]),t(`vertical`,`flex-direction: column;`,[e(`show-description`,[r(`>`,[n(`step`,`padding-bottom: 8px;`)])]),r(`>`,[n(`step`,`margin-bottom: 16px;`,[r(`&:last-child`,`margin-bottom: 0;`),r(`>`,[n(`step-indicator`,[r(`>`,[n(`step-splitor`,`
 position: absolute;
 bottom: -8px;
 width: 1px;
 margin: 0 !important;
 left: calc(var(--n-indicator-size) / 2);
 height: calc(100% - var(--n-indicator-size));
 `)])]),n(`step-content`,[E(`description`,`margin-top: 8px;`)])])])])]),t(`content-bottom`,[e(`vertical`,[r(`>`,[n(`step`,`flex-direction: column`,[r(`>`,[n(`step-line`,`display: flex;`,[r(`>`,[n(`step-splitor`,`
 margin-top: 0;
 align-self: center;
 `)])])]),r(`>`,[n(`step-content`,`margin-top: calc(var(--n-indicator-size) / 2 - var(--n-step-header-font-size) / 2);`,[n(`step-content-header`,`
 margin-left: 0;
 `),n(`step-content__description`,`
 margin-left: 0;
 `)])])])])])])]),at={...V.props,current:Number,status:{type:String,default:`process`},size:{type:String,default:`medium`},vertical:Boolean,contentPlacement:{type:String,default:`right`},"onUpdate:current":[Function,Array],onUpdateCurrent:[Function,Array]},Q=oe(`n-steps`),ae=G({name:`Steps`,props:at,slots:Object,setup(e,{slots:t}){let{mergedClsPrefixRef:n,mergedRtlRef:r}=l(e),a=b(`Steps`,r,n),o=V(`Steps`,`-steps`,it,i,e,n);return p(Q,{props:e,mergedThemeRef:o,mergedClsPrefixRef:n,stepsSlots:t}),{mergedClsPrefix:n,rtlEnabled:a}},render(){let{mergedClsPrefix:e}=this;return u(),W(`div`,{class:g([`${e}-steps`,this.rtlEnabled&&`${e}-steps--rtl`,this.vertical&&`${e}-steps--vertical`,this.contentPlacement===`bottom`&&`${e}-steps--content-bottom`])},[I(()=>f(P(this)).map((e,t)=>function(e,t){return typeof e!=`object`||!e||Array.isArray(e)?null:(e.props||={},e.props.internalIndex=t+1,e)}(e,t)))],2)}}),st=[`onClick`],$=G({name:`Step`,props:{status:String,title:String,description:String,disabled:Boolean,internalIndex:{type:Number,default:0}},slots:Object,setup(e){let t=a(Q,null);t||s(`step`,"`n-step` must be placed inside `n-steps`.");let{inlineThemeDisabled:n}=l(),{props:r,mergedThemeRef:i,mergedClsPrefixRef:o,stepsSlots:c}=t,u=A(r,`vertical`),f=A(r,`contentPlacement`),p=R(()=>{let{status:t}=e;if(t)return t;{let{internalIndex:t}=e,{current:n}=r;if(n===void 0)return`process`;if(t<n)return`finish`;if(t===n)return r.status||`process`;if(t>n)return`wait`}return`process`}),N=R(()=>{let{value:e}=p,{size:t}=r,{common:{cubicBezierEaseInOut:n},self:{stepHeaderFontWeight:a,[m(`stepHeaderFontSize`,t)]:o,[m(`indicatorIndexFontSize`,t)]:s,[m(`indicatorSize`,t)]:c,[m(`indicatorIconSize`,t)]:l,[m(`indicatorTextColor`,e)]:u,[m(`indicatorBorderColor`,e)]:A,[m(`headerTextColor`,e)]:f,[m(`splitorColor`,e)]:N,[m(`indicatorColor`,e)]:O,[m(`descriptionTextColor`,e)]:g}}=i.value;return{"--n-bezier":n,"--n-description-text-color":g,"--n-header-text-color":f,"--n-indicator-border-color":A,"--n-indicator-color":O,"--n-indicator-icon-size":l,"--n-indicator-index-font-size":s,"--n-indicator-size":c,"--n-indicator-text-color":u,"--n-splitor-color":N,"--n-step-header-font-size":o,"--n-step-header-font-weight":a}}),O=n?re(`step`,R(()=>{let{value:e}=p,{size:t}=r;return`${e[0]}${t[0]}`}),N,r):void 0;return{stepsSlots:c,mergedClsPrefix:o,vertical:u,mergedStatus:p,handleStepClick:R(()=>{if(e.disabled)return;let{onUpdateCurrent:t,"onUpdate:current":n}=r;return t||n?()=>{t&&U(t,e.internalIndex),n&&U(n,e.internalIndex)}:void 0}),cssVars:n?void 0:N,themeClass:O?.themeClass,onRender:O?.onRender,contentPlacement:f}},render(){let{mergedClsPrefix:e,onRender:t,handleStepClick:n,disabled:r,contentPlacement:i,vertical:a}=this,o=c(this.$slots.default,t=>{let n=t||this.description;return n?(u(),W(`div`,{key:1,class:g(`${e}-step-content__description`)},[I(()=>n)],2)):null}),s=(u(),W(`div`,{class:g(`${e}-step-splitor`)},null,2)),l=(u(),W(`div`,{class:g(`${e}-step-indicator`),key:i},[F(`div`,{class:g(`${e}-step-indicator-slot`)},[x(ot,null,{default:()=>c(this.$slots.icon,t=>{let{mergedStatus:n,stepsSlots:r}=this;return n!==`finish`&&n!==`error`?t||(u(),W(`div`,{key:this.internalIndex,class:g(`${e}-step-indicator-slot__index`)},[I(()=>this.internalIndex)],2)):n===`finish`?(u(),_(j,{clsPrefix:e,key:`finish`},{default:()=>T(r[`finish-icon`],()=>[(u(),_(de))])},1032,[`clsPrefix`])):n===`error`?(u(),_(j,{clsPrefix:e,key:`error`},{default:()=>T(r[`error-icon`],()=>[(u(),_(h))])},1032,[`clsPrefix`])):null})},1024)],2),a?(u(),W(M,{key:0},[I(()=>s)],64)):I(()=>null)],2)),A=(u(),W(`div`,{class:g(`${e}-step-content`)},[F(`div`,{class:g(`${e}-step-content-header`)},[F(`div`,{class:g(`${e}-step-content-header__title`)},[I(()=>T(this.$slots.title,()=>[this.title]))],2),!a&&i===`right`?(u(),W(M,{key:0},[I(()=>s)],64)):I(()=>null)],2),I(()=>o)],2)),f;return f=!a&&i===`bottom`?(u(),W(M,{key:5},[F(`div`,{class:g(`${e}-step-line`)},[I(()=>l),I(()=>s)],2),I(()=>A)],64)):(u(),W(M,{key:6},[I(()=>l),I(()=>A)],64)),t?.(),u(),W(`div`,{class:g([`${e}-step`,r&&`${e}-step--disabled`,!r&&n&&`${e}-step--clickable`,this.themeClass,o&&`${e}-step--show-description`,`${e}-step--${this.mergedStatus}-status`]),style:q(this.cssVars),onClick:n},[I(()=>f)],14,st)}}),ct={class:`mono`},lt={class:`mono`},ut={class:`mono`},dt={class:`mono`},en={class:`wizard-foot`},tn=z(G({__name:`QuickCreateModal`,props:{show:{type:Boolean}},emits:[`update:show`,`created`],setup(e,{emit:t}){let n=e,r=t,i=ie(),a=H(1),s=H(!1),c=H(``),l=H(!0),A=H(null),f=H(!1),p=o({name:``,dir:``,port:27015}),g=o(Z());ee(()=>n.show,e=>{e&&(a.value=1,c.value=``,l.value=!0,p.name=``,p.dir=``,p.port=27015,Object.assign(g,Z()),A.value=null,f.value=!1,P())});async function P(){try{A.value=await d.steamcmd(),f.value=!0}catch{f.value=!1}}function q(e){e&&(A.value=e,f.value=!0)}let b=R(()=>l.value&&f.value&&(!A.value?.installed||A.value.missing32BitLibs||B(A.value.state)));function T(e){if(e===1){if(!p.name.trim())return`请输入实例名称`;if(!p.dir.trim())return`请输入安装目录`;if(!p.port||p.port<1||p.port>65535)return`端口需在 1–65535 之间`}if(e===2){if(!g.hostname.trim())return`请输入服务器名称`;if(!g.maxPlayers||g.maxPlayers<1||g.maxPlayers>64)return`最大人数需在 1–64 之间`;if(!g.rconPassword)return`请设置 RCON 密码`}return``}function E(){let e=T(a.value);e?i.warning(e):(a.value===1&&!g.hostname&&(g.hostname=p.name.trim()),a.value===3&&P(),a.value+=1)}async function h(){for(let e of[1,2]){let t=T(e);if(t){a.value=e,i.warning(t);return}}s.value=!0,c.value=``;try{let e=et(g),t=await d.quickCreate({name:p.name.trim(),dir:p.dir.trim(),port:p.port??27015,executable:``,args:[],steamcmdPath:`steamcmd`,...e,install:l.value});r(`created`,t),r(`update:show`,!1)}catch(e){c.value=e instanceof Error?e.message:`创建失败`}finally{s.value=!1}}return(t,n)=>(u(),_(C(te),{show:e.show,preset:`card`,title:`快速创建服务器`,style:{width:`640px`,"max-width":`calc(100vw - 32px)`},"mask-closable":!s.value,"onUpdate:show":n[7]||=e=>r(`update:show`,e)},{footer:S(()=>[F(`div`,en,[x(C(Y),{disabled:s.value,onClick:n[5]||=e=>r(`update:show`,!1)},{default:S(()=>[...n[15]||=[K(` 取消 `,-1)]]),_:1},8,[`disabled`]),x(C(O),{size:8},{default:S(()=>[a.value>1?(u(),_(C(Y),{key:0,disabled:s.value,onClick:n[6]||=e=>--a.value},{default:S(()=>[...n[16]||=[K(` 上一步 `,-1)]]),_:1},8,[`disabled`])):D(``,!0),a.value<4?(u(),_(C(Y),{key:1,type:`primary`,onClick:E},{default:S(()=>[K(v(a.value===3&&!g.gslt.trim()?`跳过`:`下一步`),1)]),_:1})):(u(),_(C(Y),{key:2,type:`primary`,loading:s.value,disabled:b.value,onClick:h},{default:S(()=>[K(v(l.value?`创建并安装`:`创建`),1)]),_:1},8,[`loading`,`disabled`]))]),_:1})])]),default:S(()=>[x(C(ae),{current:a.value,size:`small`,style:{"margin-bottom":`24px`}},{default:S(()=>[x(C($),{title:`基本信息`}),x(C($),{title:`服务器设置`}),x(C($),{title:`GSLT`}),x(C($),{title:`确认`})]),_:1},8,[`current`]),c.value?(u(),_(C(L),{key:0,type:`error`,bordered:!1,style:{"margin-bottom":`16px`}},{default:S(()=>[K(v(c.value),1)]),_:1})):D(``,!0),(u(),_(C(le),{key:a.value,class:`fp-fade-enter`,model:a.value===1?p:g,"label-placement":`left`,"label-width":`110`,"require-mark-placement":`right-hanging`},{default:S(()=>[a.value===1?(u(),W(M,{key:0},[x(C(w),{label:`名称`,path:`name`},{default:S(()=>[x(C(X),{value:p.name,"onUpdate:value":n[0]||=e=>p.name=e,placeholder:`例如 match-1`},null,8,[`value`])]),_:1}),x(C(w),{label:`安装目录`,path:`dir`},{default:S(()=>[x(C(X),{value:p.dir,"onUpdate:value":n[1]||=e=>p.dir=e,class:`mono`,placeholder:`/var/lib/fragpanel/match-1`},null,8,[`value`])]),_:1}),x(C(w),{label:`端口`,path:`port`},{default:S(()=>[x(C(ue),{value:p.port,"onUpdate:value":n[2]||=e=>p.port=e,min:1,max:65535,style:{width:`180px`}},null,8,[`value`])]),_:1}),x(C(y),{depth:`3`,style:{"font-size":`13px`}},{default:S(()=>[...n[8]||=[K(` 目录不存在时会自动创建。已有实例装好 CS2 时，新实例自动共用游戏文件、秒开不重复下载（配置与插件仍独立）；第一个实例才需要下载数十 GB。 `,-1)]]),_:1})],64)):a.value===2?(u(),_(nt,{key:1,model:g,"show-gslt":!1},null,8,[`model`])):a.value===3?(u(),W(M,{key:2},[x(C(y),{depth:`2`,style:{display:`block`,"margin-bottom":`12px`,"line-height":`1.7`}},{default:S(()=>[...n[9]||=[K(` GSLT（游戏服务器登录令牌）让服务器能出现在公开列表中，并与你的 Steam 账号绑定。在 Steam 官方页面创建令牌时，App ID 填 `,-1),F(`span`,{class:`mono`},`730`,-1),K(`（CS2），备注随意，生成后把令牌粘贴到下面。 没有令牌也可以先跳过，之后在实例编辑或自动配置里补上。 `,-1)]]),_:1}),x(C(Y),{tag:`a`,href:`https://steamcommunity.com/dev/managegameservers`,target:`_blank`,rel:`noopener noreferrer`,style:{"margin-bottom":`16px`}},{icon:S(()=>[x(C(N),null,{default:S(()=>[x(C(ne))]),_:1})]),default:S(()=>[n[10]||=K(` 打开 Steam 令牌管理页 `,-1)]),_:1}),x(C(w),{label:`GSLT`,path:`gslt`},{default:S(()=>[x(C(X),{value:g.gslt,"onUpdate:value":n[3]||=e=>g.gslt=e,class:`mono`,placeholder:`可留空跳过`},null,8,[`value`])]),_:1})],64)):(u(),W(M,{key:3},[x(C(ce),{column:2,"label-placement":`left`,responsive:`screen`},{default:S(()=>[x(C(J),{label:`实例名称`},{default:S(()=>[K(v(p.name),1)]),_:1}),x(C(J),{label:`端口`},{default:S(()=>[F(`span`,ct,v(p.port),1)]),_:1}),x(C(J),{label:`安装目录`,span:2},{default:S(()=>[F(`span`,lt,v(p.dir),1)]),_:1}),x(C(J),{label:`服务器名称`},{default:S(()=>[K(v(g.hostname),1)]),_:1}),x(C(J),{label:`地图 / 模式`},{default:S(()=>[F(`span`,ut,v(g.map),1),K(` · `+v(C(tt)(g.mode))+` · `+v(g.maxPlayers)+` 人 `,1)]),_:1}),x(C(J),{label:`服务器密码`},{default:S(()=>[K(v(g.serverPassword?`已设置`:`无（公开）`),1)]),_:1}),x(C(J),{label:`GSLT`},{default:S(()=>[K(v(g.gslt.trim()?`已填写`:`未填写`),1)]),_:1}),x(C(J),{label:`VAC`},{default:S(()=>[K(v(g.vac?`开启`:`关闭（-insecure）`),1)]),_:1})]),_:1}),x(C(se),{checked:l.value,"onUpdate:checked":n[4]||=e=>l.value=e,style:{margin:`16px 0 12px`}},{default:S(()=>[...n[11]||=[K(` 创建后立即一键安装 CS2（通过 SteamCMD 下载服务端文件） `,-1)]]),_:1},8,[`checked`]),l.value?(u(),W(M,{key:0},[f.value&&A.value?.installed&&!A.value.missing32BitLibs&&!C(B)(A.value.state)?(u(),_(C(L),{key:0,type:`success`,bordered:!1},{default:S(()=>[n[12]||=K(` SteamCMD 已就绪（`,-1),F(`span`,dt,v(A.value.path),1),n[13]||=K(`）， 创建后将自动开始下载，进度见实例日志。 `,-1)]),_:1})):(u(),W(M,{key:1},[x(C(L),{type:`warning`,bordered:!1,style:{"margin-bottom":`12px`}},{default:S(()=>[K(v(f.value?A.value?.missing32BitLibs?`服务器缺少 32 位运行库，SteamCMD 跑不起来，按下方提示安装后刷新。`:`安装 CS2 需要先装好 SteamCMD，装好后即可继续创建。`:`未能确认 SteamCMD 状态；如尚未安装，请先在下方或设置页安装。`),1)]),_:1}),x(rt,{onStatus:q})],64))],64)):(u(),_(C(y),{key:1,depth:`3`,style:{display:`block`,"font-size":`13px`}},{default:S(()=>[...n[14]||=[K(` 只创建实例并生成配置文件，之后可在实例详情里点「更新」安装游戏文件。 `,-1)]]),_:1}))],64))]),_:1},8,[`model`]))]),_:1},8,[`show`,`mask-closable`]))}}),[[`__scopeId`,`data-v-c4867f30`]]);export{tn as default};