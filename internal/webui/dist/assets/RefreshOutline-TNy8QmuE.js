import{Hr as e,In as t,Ir as n,It as r,On as i,Qn as a,Qr as o,Sr as s,Xn as c,Yn as l,Yt as u,er as d,gr as f,hn as p,hr as m,it as h,jn as g,mr as _,or as v,pn as y,qr as b,rt as x,vr as S,w,wn as C,wr as T}from"./index-6yIRQqOS.js";var E=l([l(`@keyframes spin-rotate`,`
 from {
 transform: rotate(0);
 }
 to {
 transform: rotate(360deg);
 }
 `),c(`spin-container`,`
 position: relative;
 `,[c(`spin-body`,`
 position: absolute;
 top: 50%;
 left: 50%;
 transform: translateX(-50%) translateY(-50%);
 `,[r()])]),c(`spin-body`,`
 display: inline-flex;
 align-items: center;
 justify-content: center;
 flex-direction: column;
 `),c(`spin`,`
 display: inline-flex;
 height: var(--n-size);
 width: var(--n-size);
 font-size: var(--n-size);
 color: var(--n-color);
 `,[a(`rotate`,`
 animation: spin-rotate 2s linear infinite;
 `)]),c(`spin-description`,`
 display: inline-block;
 font-size: var(--n-font-size);
 color: var(--n-text-color);
 transition: color .3s var(--n-bezier);
 margin-top: 8px;
 `),c(`spin-content`,`
 opacity: 1;
 transition: opacity .3s var(--n-bezier);
 pointer-events: all;
 `,[a(`spinning`,`
 user-select: none;
 -webkit-user-select: none;
 pointer-events: none;
 opacity: var(--n-opacity-spinning);
 `)])]),D={small:20,medium:18,large:16},O={...y.props,contentClass:String,contentStyle:[Object,String],description:String,size:{type:[String,Number],default:`medium`},show:{type:Boolean,default:!0},rotate:{type:Boolean,default:!0},spinning:{type:Boolean,validator:()=>!0,default:void 0},delay:Number,...h,strokeWidth:Number},k=T({name:`Spin`,props:O,slots:Object,setup(n){let{mergedClsPrefixRef:r,inlineThemeDisabled:i}=t(n),a=y(`Spin`,`-spin`,E,w,n,r),o=_(()=>{let{size:e}=n,{common:{cubicBezierEaseInOut:t},self:r}=a.value,{opacitySpinning:i,color:o,textColor:s}=r;return{"--n-bezier":t,"--n-opacity-spinning":i,"--n-size":typeof e==`number`?C(e):r[d(`size`,e)],"--n-color":o,"--n-text-color":s}}),s=i?p(`spin`,_(()=>{let{size:e}=n;return typeof e==`number`?String(e):e[0]}),o,n):void 0,c=u(n,[`spinning`,`show`]),l=b(!1);return e(e=>{let t;if(c.value){let{delay:r}=n;if(r){t=window.setTimeout(()=>{l.value=!0},r),e(()=>{clearTimeout(t)});return}}l.value=c.value}),{mergedClsPrefix:r,active:l,mergedStrokeWidth:_(()=>{let{strokeWidth:e}=n;if(e!==void 0)return e;let{size:t}=n;return D[typeof t==`number`?`medium`:t]}),cssVars:i?void 0:o,themeClass:s?.themeClass,onRender:s?.onRender}},render(){let{$slots:e,mergedClsPrefix:t,description:r}=this,a=e.icon&&this.rotate,c=(r||e.description)&&(n(),S(`div`,{class:i(`${t}-spin-description`)},[g(()=>r||e.description?.())],2)),l=e.icon?(n(),S(`div`,{key:1,class:i([`${t}-spin-body`,this.themeClass])},[m(`div`,{class:i([`${t}-spin`,a&&`${t}-spin--rotate`]),style:o(e.default?``:this.cssVars)},[g(()=>e.icon())],6),g(()=>c)],2)):(n(),S(`div`,{key:2,class:i([`${t}-spin-body`,this.themeClass])},[(n(),f(x,{clsPrefix:t,style:o(e.default?``:this.cssVars),stroke:this.stroke,"stroke-width":this.mergedStrokeWidth,radius:this.radius,scale:this.scale,class:i(`${t}-spin`)},null,8,[`clsPrefix`,`style`,`stroke`,`stroke-width`,`radius`,`scale`,`class`])),g(()=>c)],2));return this.onRender?.(),e.default?(n(),S(`div`,{key:3,class:i([`${t}-spin-container`,this.themeClass]),style:o(this.cssVars)},[m(`div`,{class:i([`${t}-spin-content`,this.active&&`${t}-spin-content--spinning`,this.contentClass]),style:o(this.contentStyle)},[g(()=>e.default?.())],6),s(v,{name:`fade-in-transition`},{default:()=>this.active?l:null},1024)],6)):l}}),A={xmlns:`http://www.w3.org/2000/svg`,"xmlns:xlink":`http://www.w3.org/1999/xlink`,viewBox:`0 0 512 512`},j=T({name:`RefreshOutline`,render:function(e,t){return n(),S(`svg`,A,t[0]||=[m(`path`,{d:`M320 146s24.36-12-64-12a160 160 0 1 0 160 160`,fill:`none`,stroke:`currentColor`,"stroke-linecap":`round`,"stroke-miterlimit":`10`,"stroke-width":`32`},null,-1),m(`path`,{fill:`none`,stroke:`currentColor`,"stroke-linecap":`round`,"stroke-linejoin":`round`,"stroke-width":`32`,d:`M256 58l80 80l-80 80`},null,-1)])}});export{k as n,j as t};