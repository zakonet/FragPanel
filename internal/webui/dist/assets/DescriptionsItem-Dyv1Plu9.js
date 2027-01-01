import{$n as e,In as t,Ir as n,Kt as r,M,On as a,P as o,Qn as s,Qr as c,Xn as l,Yn as u,Yt as d,Zn as f,er as p,hn as m,hr as h,jn as g,mr as _,nr as v,pn as y,tr as b,vr as x,wr as S,yn as C}from"./index-6yIRQqOS.js";function w(e,t=`default`,n=[]){let{children:r}=e;if(typeof r==`object`&&r&&!Array.isArray(r)){let e=r[t];if(typeof e==`function`)return e()}return n}var T=u([l(`descriptions`,{fontSize:`var(--n-font-size)`},[l(`descriptions-separator`,`
 display: inline-block;
 margin: 0 8px 0 2px;
 `),l(`descriptions-table-wrapper`,[l(`descriptions-table`,[l(`descriptions-table-row`,[l(`descriptions-table-header`,{padding:`var(--n-th-padding)`}),l(`descriptions-table-content`,{padding:`var(--n-td-padding)`})])])]),e(`bordered`,[l(`descriptions-table-wrapper`,[l(`descriptions-table`,[l(`descriptions-table-row`,[u(`&:last-child`,[l(`descriptions-table-content`,{paddingBottom:0})])])])])]),s(`left-label-placement`,[l(`descriptions-table-content`,[u(`> *`,{verticalAlign:`top`})])]),s(`left-label-align`,[u(`th`,{textAlign:`left`})]),s(`center-label-align`,[u(`th`,{textAlign:`center`})]),s(`right-label-align`,[u(`th`,{textAlign:`right`})]),s(`bordered`,[l(`descriptions-table-wrapper`,`
 border-radius: var(--n-border-radius);
 overflow: hidden;
 background: var(--n-merged-td-color);
 border: 1px solid var(--n-merged-border-color);
 `,[l(`descriptions-table`,[l(`descriptions-table-row`,[u(`&:not(:last-child)`,[l(`descriptions-table-content`,{borderBottom:`1px solid var(--n-merged-border-color)`}),l(`descriptions-table-header`,{borderBottom:`1px solid var(--n-merged-border-color)`})]),l(`descriptions-table-header`,`
 font-weight: 400;
 background-clip: padding-box;
 background-color: var(--n-merged-th-color);
 `,[u(`&:not(:last-child)`,{borderRight:`1px solid var(--n-merged-border-color)`})]),l(`descriptions-table-content`,[u(`&:not(:last-child)`,{borderRight:`1px solid var(--n-merged-border-color)`})])])])])]),l(`descriptions-header`,`
 font-weight: var(--n-th-font-weight);
 font-size: 18px;
 transition: color .3s var(--n-bezier);
 line-height: var(--n-line-height);
 margin-bottom: 16px;
 color: var(--n-title-text-color);
 `),l(`descriptions-table-wrapper`,`
 transition:
 background-color .3s var(--n-bezier),
 border-color .3s var(--n-bezier);
 `,[l(`descriptions-table`,`
 width: 100%;
 border-collapse: separate;
 border-spacing: 0;
 box-sizing: border-box;
 `,[l(`descriptions-table-row`,`
 box-sizing: border-box;
 transition: border-color .3s var(--n-bezier);
 `,[l(`descriptions-table-header`,`
 font-weight: var(--n-th-font-weight);
 line-height: var(--n-line-height);
 display: table-cell;
 box-sizing: border-box;
 color: var(--n-th-text-color);
 transition:
 color .3s var(--n-bezier),
 background-color .3s var(--n-bezier),
 border-color .3s var(--n-bezier);
 `),l(`descriptions-table-content`,`
 vertical-align: top;
 line-height: var(--n-line-height);
 display: table-cell;
 box-sizing: border-box;
 color: var(--n-td-text-color);
 transition:
 color .3s var(--n-bezier),
 background-color .3s var(--n-bezier),
 border-color .3s var(--n-bezier);
 `,[f(`content`,`
 transition: color .3s var(--n-bezier);
 display: inline-block;
 color: var(--n-td-text-color);
 `)]),f(`label`,`
 font-weight: var(--n-th-font-weight);
 transition: color .3s var(--n-bezier);
 display: inline-block;
 margin-right: 14px;
 color: var(--n-th-text-color);
 `)])])])]),l(`descriptions-table-wrapper`,`
 --n-merged-th-color: var(--n-th-color);
 --n-merged-td-color: var(--n-td-color);
 --n-merged-border-color: var(--n-border-color);
 `),b(l(`descriptions-table-wrapper`,`
 --n-merged-th-color: var(--n-th-color-modal);
 --n-merged-td-color: var(--n-td-color-modal);
 --n-merged-border-color: var(--n-border-color-modal);
 `)),v(l(`descriptions-table-wrapper`,`
 --n-merged-th-color: var(--n-th-color-popover);
 --n-merged-td-color: var(--n-td-color-popover);
 --n-merged-border-color: var(--n-border-color-popover);
 `))]),E=[`colspan`],D=[`colspan`],O=[`colspan`],k=[`colspan`],A={...y.props,title:String,column:{type:Number,default:3},columns:Number,labelPlacement:{type:String,default:`top`},labelAlign:{type:String,default:`left`},separator:{type:String,default:`:`},size:String,bordered:Boolean,labelClass:String,labelStyle:[Object,String],contentClass:String,contentStyle:[Object,String]},j=S({name:`Descriptions`,props:A,slots:Object,setup(e){let{mergedClsPrefixRef:n,inlineThemeDisabled:r,mergedComponentPropsRef:a}=t(e),o=_(()=>e.size||a?.value?.Descriptions?.size||`medium`),s=y(`Descriptions`,`-descriptions`,T,M,e,n),c=_(()=>{let{bordered:t}=e,n=o.value,{common:{cubicBezierEaseInOut:r},self:{titleTextColor:M,thColor:a,thColorModal:c,thColorPopover:l,thTextColor:u,thFontWeight:d,tdTextColor:f,tdColor:m,tdColorModal:h,tdColorPopover:g,borderColor:_,borderColorModal:v,borderColorPopover:y,borderRadius:b,lineHeight:x,[p(`fontSize`,n)]:S,[p(t?`thPaddingBordered`:`thPadding`,n)]:C,[p(t?`tdPaddingBordered`:`tdPadding`,n)]:w}}=s.value;return{"--n-title-text-color":M,"--n-th-padding":C,"--n-td-padding":w,"--n-font-size":S,"--n-bezier":r,"--n-th-font-weight":d,"--n-line-height":x,"--n-th-text-color":u,"--n-td-text-color":f,"--n-th-color":a,"--n-th-color-modal":c,"--n-th-color-popover":l,"--n-td-color":m,"--n-td-color-modal":h,"--n-td-color-popover":g,"--n-border-radius":b,"--n-border-color":_,"--n-border-color-modal":v,"--n-border-color-popover":y}}),l=r?m(`descriptions`,_(()=>{let t=``,{bordered:n}=e;return n&&(t+=`a`),t+=o.value[0]}),c,e):void 0;return{mergedClsPrefix:n,cssVars:r?void 0:c,themeClass:l?.themeClass,onRender:l?.onRender,compitableColumn:d(e,[`columns`,`column`]),inlineThemeDisabled:r,mergedSize:o}},render(){let e=this.$slots.default,t=e?r(e()):[];t.length;let{contentClass:M,labelClass:s,compitableColumn:l,labelPlacement:u,labelAlign:d,mergedSize:f,bordered:p,title:m,cssVars:_,mergedClsPrefix:v,separator:y,onRender:b}=this;b?.();let S=t.filter(e=>typeof e==`object`&&e&&!Array.isArray(e)?e.type&&e.type.DESCRIPTION_ITEM_FLAG:!1),T=S.reduce((e,t,r)=>{let o=t.props||{},d=S.length-1===r,f=[`label`in o?o.label:w(t,`label`)],m=[w(t)],_=o.span||1,b=e.span;e.span+=_;let C=o.labelStyle||o[`label-style`]||this.labelStyle,T=o.contentStyle||o[`content-style`]||this.contentStyle;if(u===`left`)p?e.row.push((n(),x(`th`,{key:1,class:a([`${v}-descriptions-table-header`,s]),colspan:1,style:c(C)},[g(()=>f)],6)),(n(),x(`td`,{key:2,class:a([`${v}-descriptions-table-content`,M]),colspan:d?(l-b)*2+1:_*2-1,style:c(T)},[g(()=>m)],14,E))):e.row.push((n(),x(`td`,{key:3,class:a(`${v}-descriptions-table-content`),colspan:d?(l-b)*2:_*2},[h(`span`,{class:a([`${v}-descriptions-table-content__label`,s]),style:c(C)},[g(()=>[...f,y&&(n(),x(`span`,{key:4,class:a(`${v}-descriptions-separator`)},[g(()=>y)],2))])],6),h(`span`,{class:a([`${v}-descriptions-table-content__content`,M]),style:c(T)},[g(()=>m)],6)],10,D)));else{let t=d?(l-b)*2:_*2;e.row.push((n(),x(`th`,{key:5,class:a([`${v}-descriptions-table-header`,s]),colspan:t,style:c(C)},[g(()=>f)],14,O))),e.secondRow.push((n(),x(`td`,{key:6,class:a([`${v}-descriptions-table-content`,M]),colspan:t,style:c(T)},[g(()=>m)],14,k)))}return(e.span>=l||d)&&(e.span=0,e.row.length&&(e.rows.push(e.row),e.row=[]),u!==`left`&&e.secondRow.length&&(e.rows.push(e.secondRow),e.secondRow=[])),e},{span:0,row:[],secondRow:[],rows:[]}).rows.map(e=>(n(),x(`tr`,{class:a(`${v}-descriptions-table-row`)},[g(()=>e)],2)));return n(),x(`div`,{style:c(_),class:a([`${v}-descriptions`,this.themeClass,`${v}-descriptions--${u}-label-placement`,`${v}-descriptions--${d}-label-align`,`${v}-descriptions--${f}-size`,p&&`${v}-descriptions--bordered`])},[m||this.$slots.header?(n(),x(`div`,{key:0,class:a(`${v}-descriptions-header`)},[g(()=>m||o(this,`header`))],2)):g(()=>null),h(`div`,{class:a(`${v}-descriptions-table-wrapper`)},[h(`table`,{class:a(`${v}-descriptions-table`)},[h(`tbody`,null,[g(()=>u===`top`&&(n(),x(`tr`,{class:a(`${v}-descriptions-table-row`),style:{visibility:`collapse`}},[g(()=>C(l*2,(n(),x(`td`))))],2))),g(()=>T)])],2)],2)],6)}}),i=S({name:`DescriptionsItem`,DESCRIPTION_ITEM_FLAG:!0,props:{label:String,span:{type:Number,default:1},labelClass:String,labelStyle:[Object,String],contentClass:String,contentStyle:[Object,String]},slots:Object,render(){return null}});export{j as n,i as t};