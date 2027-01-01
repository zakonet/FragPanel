import{Dr as e,E,Hn as n,In as r,Ir as i,Jr as a,Lr as o,On as s,Qn as c,Qr as l,Rt as u,Xn as d,Yn as f,Zn as p,hn as m,jn as h,mr as g,nr as _,pn as v,tr as y,vr as b,wr as x,zn as S}from"./index-BN4xZ2aU.js";var C=f([d(`list`,`
 --n-merged-border-color: var(--n-border-color);
 --n-merged-color: var(--n-color);
 --n-merged-color-hover: var(--n-color-hover);
 margin: 0;
 font-size: var(--n-font-size);
 transition:
 background-color .3s var(--n-bezier),
 color .3s var(--n-bezier),
 border-color .3s var(--n-bezier);
 padding: 0;
 list-style-type: none;
 color: var(--n-text-color);
 background-color: var(--n-merged-color);
 `,[c(`show-divider`,[d(`list-item`,[f(`&:not(:last-child)`,[p(`divider`,`
 background-color: var(--n-merged-border-color);
 `)])])]),c(`clickable`,[d(`list-item`,`
 cursor: pointer;
 `)]),c(`bordered`,`
 border: 1px solid var(--n-merged-border-color);
 border-radius: var(--n-border-radius);
 `),c(`hoverable`,[d(`list-item`,`
 border-radius: var(--n-border-radius);
 `,[f(`&:hover`,`
 background-color: var(--n-merged-color-hover);
 `,[p(`divider`,`
 background-color: transparent;
 `)])])]),c(`bordered, hoverable`,[d(`list-item`,`
 padding: 12px 20px;
 `),p(`header, footer`,`
 padding: 12px 20px;
 `)]),p(`header, footer`,`
 padding: 12px 0;
 box-sizing: border-box;
 transition: border-color .3s var(--n-bezier);
 `,[f(`&:not(:last-child)`,`
 border-bottom: 1px solid var(--n-merged-border-color);
 `)]),d(`list-item`,`
 position: relative;
 padding: 12px 0; 
 box-sizing: border-box;
 display: flex;
 flex-wrap: nowrap;
 align-items: center;
 transition:
 background-color .3s var(--n-bezier),
 border-color .3s var(--n-bezier);
 `,[p(`prefix`,`
 margin-right: 20px;
 flex: 0;
 `),p(`suffix`,`
 margin-left: 20px;
 flex: 0;
 `),p(`main`,`
 flex: 1;
 `),p(`divider`,`
 height: 1px;
 position: absolute;
 bottom: 0;
 left: 0;
 right: 0;
 background-color: transparent;
 transition: background-color .3s var(--n-bezier);
 pointer-events: none;
 `)])]),y(d(`list`,`
 --n-merged-color-hover: var(--n-color-hover-modal);
 --n-merged-color: var(--n-color-modal);
 --n-merged-border-color: var(--n-border-color-modal);
 `)),_(d(`list`,`
 --n-merged-color-hover: var(--n-color-hover-popover);
 --n-merged-color: var(--n-color-popover);
 --n-merged-border-color: var(--n-border-color-popover);
 `))]),w={...v.props,size:{type:String,default:`medium`},bordered:Boolean,clickable:Boolean,hoverable:Boolean,showDivider:{type:Boolean,default:!0}},T=S(`n-list`),t=x({name:`List`,props:w,slots:Object,setup(e){let{mergedClsPrefixRef:n,inlineThemeDisabled:i,mergedRtlRef:s}=r(e),c=u(`List`,s,n),l=v(`List`,`-list`,C,E,e,n);o(T,{showDividerRef:a(e,`showDivider`),mergedClsPrefixRef:n});let d=g(()=>{let{common:{cubicBezierEaseInOut:e},self:{fontSize:E,textColor:n,color:r,colorModal:i,colorPopover:a,borderColor:o,borderColorModal:s,borderColorPopover:c,borderRadius:u,colorHover:d,colorHoverModal:f,colorHoverPopover:p}}=l.value;return{"--n-font-size":E,"--n-bezier":e,"--n-text-color":n,"--n-color":r,"--n-border-radius":u,"--n-border-color":o,"--n-border-color-modal":s,"--n-border-color-popover":c,"--n-color-modal":i,"--n-color-popover":a,"--n-color-hover":d,"--n-color-hover-modal":f,"--n-color-hover-popover":p}}),f=i?m(`list`,void 0,d,e):void 0;return{mergedClsPrefix:n,rtlEnabled:c,cssVars:i?void 0:d,themeClass:f?.themeClass,onRender:f?.onRender}},render(){let{$slots:e,mergedClsPrefix:E,onRender:n}=this;return n?.(),i(),b(`ul`,{class:s([`${E}-list`,this.rtlEnabled&&`${E}-list--rtl`,this.bordered&&`${E}-list--bordered`,this.showDivider&&`${E}-list--show-divider`,this.hoverable&&`${E}-list--hoverable`,this.clickable&&`${E}-list--clickable`,this.themeClass]),style:l(this.cssVars)},[e.header?(i(),b(`div`,{key:0,class:s(`${E}-list__header`)},[h(()=>e.header())],2)):h(()=>null),h(()=>e.default?.()),e.footer?(i(),b(`div`,{key:2,class:s(`${E}-list__footer`)},[h(()=>e.footer())],2)):h(()=>null)],6)}}),D=x({name:`ListItem`,slots:Object,setup(){let E=e(T,null);return E||n(`list-item`,"`n-list-item` must be placed in `n-list`."),{showDivider:E.showDividerRef,mergedClsPrefix:E.mergedClsPrefixRef}},render(){let{$slots:e,mergedClsPrefix:E}=this;return i(),b(`li`,{class:s(`${E}-list-item`)},[e.prefix?(i(),b(`div`,{key:0,class:s(`${E}-list-item__prefix`)},[h(()=>e.prefix())],2)):h(()=>null),e.default?(i(),b(`div`,{key:2,class:s(`${E}-list-item__main`)},[h(()=>e.default())],2)):h(()=>null),e.suffix?(i(),b(`div`,{key:4,class:s(`${E}-list-item__suffix`)},[h(()=>e.suffix())],2)):h(()=>null),h(()=>this.showDivider&&(i(),b(`div`,{class:s(`${E}-list-item__divider`)},null,2)))],2)}});export{t as n,D as t};