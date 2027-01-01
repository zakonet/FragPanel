import{Er as e,In as t,Ir as n,Or as r,Xn as i,Yn as a,_n as o,dr as s,er as c,jn as l,mr as u,nt as d,pn as f,vr as p,wn as m,wr as h,yn as g}from"./index-BzaSAQVe.js";var _=!1,v={name:`Skeleton`,common:o,self:function(e){let{heightSmall:t,heightMedium:n,heightLarge:r,borderRadius:i}=e;return{color:`#eee`,colorEnd:`#ddd`,borderRadius:i,heightSmall:t,heightMedium:n,heightLarge:r}}},y=a([i(`skeleton`,`
 height: 1em;
 width: 100%;
 transition:
 --n-color-start .3s var(--n-bezier),
 --n-color-end .3s var(--n-bezier),
 background-color .3s var(--n-bezier);
 animation: 2s skeleton-loading infinite cubic-bezier(0.36, 0, 0.64, 1);
 background-color: var(--n-color-start);
 `),a(`@keyframes skeleton-loading`,`
 0% {
 background: var(--n-color-start);
 }
 40% {
 background: var(--n-color-end);
 }
 80% {
 background: var(--n-color-start);
 }
 100% {
 background: var(--n-color-start);
 }
 `)]),b={...f.props,text:Boolean,round:Boolean,circle:Boolean,height:[String,Number],width:[String,Number],size:String,repeat:{type:Number,default:1},animated:{type:Boolean,default:!0},sharp:{type:Boolean,default:!0}},x=h({name:`Skeleton`,inheritAttrs:!1,props:b,setup(e){if(d&&window.CSS&&!_&&(_=!0,`registerProperty`in window?.CSS))try{CSS.registerProperty({name:`--n-color-start`,syntax:`<color>`,inherits:!1,initialValue:`#0000`}),CSS.registerProperty({name:`--n-color-end`,syntax:`<color>`,inherits:!1,initialValue:`#0000`})}catch{}let{mergedClsPrefixRef:n,mergedComponentPropsRef:r}=t(e),i=u(()=>e.size||r?.value?.Skeleton?.size),a=f(`Skeleton`,`-skeleton`,y,v,e,n);return{mergedClsPrefix:n,style:u(()=>{let t=a.value,{common:{cubicBezierEaseInOut:n}}=t,r=t.self,{color:o,colorEnd:s,borderRadius:l}=r,u,{circle:d,sharp:f,round:p,width:h,height:g,text:_,animated:v}=e,y=i.value;y!==void 0&&(u=r[c(`height`,y)]);let b=d?h??g??u:h,x=(d?h??g:g)??u;return{display:_?`inline-block`:``,verticalAlign:_?`-0.125em`:``,borderRadius:d?`50%`:p?`4096px`:f?``:l,width:typeof b==`number`?m(b):b,height:typeof x==`number`?m(x):x,animation:v?``:`none`,"--n-bezier":n,"--n-color-start":o,"--n-color-end":s}})}},render(){let{repeat:t,style:i,mergedClsPrefix:a,$attrs:o}=this,c=e(`div`,r({class:`${a}-skeleton`,style:i},o));return t>1?(n(),p(s,{key:1},[l(()=>g(t,null).map(e=>[c,`
`]))],64)):c}});export{x as t};