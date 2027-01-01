import{Dn as e,Dr as t,Ht as n,In as r,Ir as i,Jr as a,Lr as o,On as s,Qn as c,Qr as l,Rt as u,Sr as d,Xn as f,Yn as p,Zn as m,Zt as h,at as g,ct as _,dr as v,er as y,gr as b,hn as x,hr as S,in as C,jn as w,mr as T,nr as E,ot as D,pn as O,q as k,qr as A,qt as j,tn as M,tr as N,vn as P,vr as F,wr as I,zn as L}from"./index-BN4xZ2aU.js";var R=p([f(`checkbox`,`
 font-size: var(--n-font-size);
 outline: none;
 cursor: pointer;
 display: inline-flex;
 flex-wrap: nowrap;
 align-items: flex-start;
 word-break: break-word;
 line-height: var(--n-size);
 --n-merged-color-table: var(--n-color-table);
 `,[c(`show-label`,`line-height: var(--n-label-line-height);`),p(`&:hover`,[f(`checkbox-box`,[m(`border`,`border: var(--n-border-checked);`)])]),p(`&:focus:not(:active)`,[f(`checkbox-box`,[m(`border`,`
 border: var(--n-border-focus);
 box-shadow: var(--n-box-shadow-focus);
 `)])]),c(`inside-table`,[f(`checkbox-box`,`
 background-color: var(--n-merged-color-table);
 `)]),c(`checked`,[f(`checkbox-box`,`
 background-color: var(--n-color-checked);
 `,[f(`checkbox-icon`,[p(`.check-icon`,`
 opacity: 1;
 transform: scale(1);
 `)])])]),c(`indeterminate`,[f(`checkbox-box`,[f(`checkbox-icon`,[p(`.check-icon`,`
 opacity: 0;
 transform: scale(.5);
 `),p(`.line-icon`,`
 opacity: 1;
 transform: scale(1);
 `)])])]),c(`checked, indeterminate`,[p(`&:focus:not(:active)`,[f(`checkbox-box`,[m(`border`,`
 border: var(--n-border-checked);
 box-shadow: var(--n-box-shadow-focus);
 `)])]),f(`checkbox-box`,`
 background-color: var(--n-color-checked);
 border-left: 0;
 border-top: 0;
 `,[m(`border`,{border:`var(--n-border-checked)`})])]),c(`disabled`,{cursor:`not-allowed`},[c(`checked`,[f(`checkbox-box`,`
 background-color: var(--n-color-disabled-checked);
 `,[m(`border`,{border:`var(--n-border-disabled-checked)`}),f(`checkbox-icon`,[p(`.check-icon, .line-icon`,{fill:`var(--n-check-mark-color-disabled-checked)`})])])]),f(`checkbox-box`,`
 background-color: var(--n-color-disabled);
 `,[m(`border`,`
 border: var(--n-border-disabled);
 `),f(`checkbox-icon`,[p(`.check-icon, .line-icon`,`
 fill: var(--n-check-mark-color-disabled);
 `)])]),m(`label`,`
 color: var(--n-text-color-disabled);
 `)]),f(`checkbox-box-wrapper`,`
 position: relative;
 width: var(--n-size);
 flex-shrink: 0;
 flex-grow: 0;
 user-select: none;
 -webkit-user-select: none;
 `),f(`checkbox-box`,`
 position: absolute;
 left: 0;
 top: 50%;
 transform: translateY(-50%);
 height: var(--n-size);
 width: var(--n-size);
 display: inline-block;
 box-sizing: border-box;
 border-radius: var(--n-border-radius);
 background-color: var(--n-color);
 transition: background-color 0.3s var(--n-bezier);
 `,[m(`border`,`
 transition:
 border-color .3s var(--n-bezier),
 box-shadow .3s var(--n-bezier);
 border-radius: inherit;
 position: absolute;
 left: 0;
 right: 0;
 top: 0;
 bottom: 0;
 border: var(--n-border);
 `),f(`checkbox-icon`,`
 display: flex;
 align-items: center;
 justify-content: center;
 position: absolute;
 left: 1px;
 right: 1px;
 top: 1px;
 bottom: 1px;
 `,[p(`.check-icon, .line-icon`,`
 width: 100%;
 fill: var(--n-check-mark-color);
 opacity: 0;
 transform: scale(0.5);
 transform-origin: center;
 transition:
 fill 0.3s var(--n-bezier),
 transform 0.3s var(--n-bezier),
 opacity 0.3s var(--n-bezier),
 border-color 0.3s var(--n-bezier);
 `),g({left:`1px`,top:`1px`})])]),m(`label`,`
 color: var(--n-text-color);
 transition: color .3s var(--n-bezier);
 user-select: none;
 -webkit-user-select: none;
 padding: var(--n-label-padding);
 font-weight: var(--n-label-font-weight);
 `,[p(`&:empty`,{display:`none`})])]),N(f(`checkbox`,`
 --n-merged-color-table: var(--n-color-table-modal);
 `)),E(f(`checkbox`,`
 --n-merged-color-table: var(--n-color-table-popover);
 `))]),z=[`id`],B=[`tabindex`,`aria-checked`,`aria-labelledby`,`onKeyup`,`onKeydown`,`onClick`],V={...O.props,size:String,checked:{type:[Boolean,String,Number],default:void 0},defaultChecked:{type:[Boolean,String,Number],default:!1},value:[String,Number],disabled:{type:Boolean,default:void 0},indeterminate:Boolean,label:String,focusable:{type:Boolean,default:!0},checkedValue:{type:[Boolean,String,Number],default:!0},uncheckedValue:{type:[Boolean,String,Number],default:!1},"onUpdate:checked":[Function,Array],onUpdateChecked:[Function,Array],privateInsideTable:Boolean,onChange:[Function,Array]},H=I({name:`Checkbox`,props:V,setup(e){let n=t(U,null),i=A(null),{mergedClsPrefixRef:o,inlineThemeDisabled:s,mergedRtlRef:c,mergedComponentPropsRef:l}=r(e),d=A(e.defaultChecked),f=a(e,`checked`),p=h(f,d),m=M(()=>{if(n){let t=n.valueSetRef.value;return t&&e.value!==void 0?t.has(e.value):!1}return p.value===e.checkedValue}),g=_(e,{mergedSize(t){let{size:r}=e;if(r!==void 0)return r;if(n){let{value:e}=n.mergedSizeRef;if(e!==void 0)return e}if(t){let{mergedSize:e}=t;if(e!==void 0)return e.value}return l?.value?.Checkbox?.size||`medium`},mergedDisabled(t){let{disabled:r}=e;if(r!==void 0)return r;if(n){if(n.disabledRef.value)return!0;let{maxRef:{value:e},checkedCountRef:t}=n;if(e!==void 0&&t.value>=e&&!m.value)return!0;let{minRef:{value:r}}=n;if(r!==void 0&&t.value<=r&&m.value)return!0}return t?t.disabled.value:!1}}),{mergedDisabledRef:v,mergedSizeRef:b}=g,S=O(`Checkbox`,`-checkbox`,R,k,e,o);function C(t){if(n&&e.value!==void 0)n.toggleCheckbox(!m.value,e.value);else{let{onChange:n,"onUpdate:checked":r,onUpdateChecked:i}=e,{nTriggerFormInput:a,nTriggerFormChange:o}=g,s=m.value?e.uncheckedValue:e.checkedValue;r&&j(r,s,t),i&&j(i,s,t),n&&j(n,s,t),a(),o(),d.value=s}}let w={focus:()=>{i.value?.focus()},blur:()=>{i.value?.blur()}},E=u(`Checkbox`,c,o),D=T(()=>{let{value:e}=b,{common:{cubicBezierEaseInOut:t},self:{borderRadius:n,color:r,colorChecked:i,colorDisabled:a,colorTableHeader:o,colorTableHeaderModal:s,colorTableHeaderPopover:c,checkMarkColor:l,checkMarkColorDisabled:u,border:d,borderFocus:f,borderDisabled:p,borderChecked:m,boxShadowFocus:h,textColor:g,textColorDisabled:_,checkMarkColorDisabledChecked:v,colorDisabledChecked:x,borderDisabledChecked:C,labelPadding:w,labelLineHeight:T,labelFontWeight:E,[y(`fontSize`,e)]:D,[y(`size`,e)]:O}}=S.value;return{"--n-label-line-height":T,"--n-label-font-weight":E,"--n-size":O,"--n-bezier":t,"--n-border-radius":n,"--n-border":d,"--n-border-checked":m,"--n-border-focus":f,"--n-border-disabled":p,"--n-border-disabled-checked":C,"--n-box-shadow-focus":h,"--n-color":r,"--n-color-checked":i,"--n-color-table":o,"--n-color-table-modal":s,"--n-color-table-popover":c,"--n-color-disabled":a,"--n-color-disabled-checked":x,"--n-text-color":g,"--n-text-color-disabled":_,"--n-check-mark-color":l,"--n-check-mark-color-disabled":u,"--n-check-mark-color-disabled-checked":v,"--n-font-size":D,"--n-label-padding":w}}),N=s?x(`checkbox`,T(()=>b.value[0]),D,e):void 0;return Object.assign(g,w,{rtlEnabled:E,selfRef:i,mergedClsPrefix:o,mergedDisabled:v,renderedChecked:m,mergedTheme:S,labelId:P(),handleClick:function(e){v.value||C(e)},handleKeyUp:function(e){if(!v.value)switch(e.key){case` `:case`Enter`:C(e)}},handleKeyDown:function(e){e.key===` `&&e.preventDefault()},cssVars:s?void 0:D,themeClass:N?.themeClass,onRender:N?.onRender})},render(){let{$slots:t,renderedChecked:r,mergedDisabled:a,indeterminate:o,privateInsideTable:c,cssVars:u,labelId:f,label:p,mergedClsPrefix:m,focusable:h,handleKeyUp:g,handleKeyDown:_,handleClick:v}=this;this.onRender?.();let y=n(t.default,e=>p||e?(i(),F(`span`,{key:1,class:s(`${m}-checkbox__label`),id:f},[w(()=>p||e)],10,z)):null);return(()=>{let t=e(`70be6e74cd27cb50`);return i(),F(`div`,{ref:`selfRef`,class:s([`${m}-checkbox`,this.themeClass,this.rtlEnabled&&`${m}-checkbox--rtl`,r&&`${m}-checkbox--checked`,a&&`${m}-checkbox--disabled`,o&&`${m}-checkbox--indeterminate`,c&&`${m}-checkbox--inside-table`,y&&`${m}-checkbox--show-label`]),tabindex:a||!h?void 0:0,role:`checkbox`,"aria-checked":o?`mixed`:r,"aria-labelledby":f,style:l(u),onKeyup:g,onKeydown:_,onClick:v,onMousedown:t[0]||=()=>{C(`selectstart`,window,e=>{e.preventDefault()},{once:!0})}},[S(`div`,{class:s(`${m}-checkbox-box-wrapper`)},[t[1]||=w(`\xA0`,-1),S(`div`,{class:s(`${m}-checkbox-box`)},[d(D,null,{default:()=>this.indeterminate?(i(),F(`div`,{key:`indeterminate`,class:s(`${m}-checkbox-icon`)},[w(()=>(()=>{let t=e(`c6eed899356c8404`);return t[0]||=S(`svg`,{viewBox:`0 0 100 100`,class:`line-icon`},[S(`path`,{d:`M80.2,55.5H21.4c-2.8,0-5.1-2.5-5.1-5.5l0,0c0-3,2.3-5.5,5.1-5.5h58.7c2.8,0,5.1,2.5,5.1,5.5l0,0C85.2,53.1,82.9,55.5,80.2,55.5z`})],-1)})())],2)):(i(),F(`div`,{key:`check`,class:s(`${m}-checkbox-icon`)},[w(()=>(()=>{let t=e(`75be776d8875fa17`);return t[0]||=S(`svg`,{viewBox:`0 0 64 64`,class:`check-icon`},[S(`path`,{d:`M50.42,16.76L22.34,39.45l-8.1-11.46c-1.12-1.58-3.3-1.96-4.88-0.84c-1.58,1.12-1.95,3.3-0.84,4.88l10.26,14.51  c0.56,0.79,1.42,1.31,2.38,1.45c0.16,0.02,0.32,0.03,0.48,0.03c0.8,0,1.57-0.27,2.2-0.78l30.99-25.03c1.5-1.21,1.74-3.42,0.52-4.92  C54.13,15.78,51.93,15.55,50.42,16.76z`})],-1)})())],2))},1024),S(`div`,{class:s(`${m}-checkbox-box__border`)},null,2)],2)],2),w(()=>y)],46,B)})()}}),U=L(`n-checkbox-group`),W=I({name:`CheckboxGroup`,props:{min:Number,max:Number,size:String,options:Array,labelField:{type:String,default:`label`},valueField:{type:String,default:`value`},value:Array,defaultValue:{type:Array,default:null},disabled:{type:Boolean,default:void 0},"onUpdate:value":[Function,Array],onUpdateValue:[Function,Array],onChange:[Function,Array]},setup(e){let{mergedClsPrefixRef:t}=r(e),n=_(e),{mergedSizeRef:i,mergedDisabledRef:s}=n,c=A(e.defaultValue),l=T(()=>e.value),u=h(l,c),d=T(()=>u.value?.length||0),f=T(()=>Array.isArray(u.value)?new Set(u.value):new Set);return o(U,{checkedCountRef:d,maxRef:a(e,`max`),minRef:a(e,`min`),valueSetRef:f,disabledRef:s,mergedSizeRef:i,toggleCheckbox:function(t,r){let{nTriggerFormInput:i,nTriggerFormChange:a}=n,{onChange:o,"onUpdate:value":s,onUpdateValue:l}=e;if(Array.isArray(u.value)){let e=Array.from(u.value),n=e.findIndex(e=>e===r);t?~n||(e.push(r),l&&j(l,e,{actionType:`check`,value:r}),s&&j(s,e,{actionType:`check`,value:r}),i(),a(),c.value=e,o&&j(o,e)):~n&&(e.splice(n,1),l&&j(l,e,{actionType:`uncheck`,value:r}),s&&j(s,e,{actionType:`uncheck`,value:r}),o&&j(o,e),c.value=e,i(),a())}else t?(l&&j(l,[r],{actionType:`check`,value:r}),s&&j(s,[r],{actionType:`check`,value:r}),o&&j(o,[r]),c.value=[r]):(l&&j(l,[],{actionType:`uncheck`,value:r}),s&&j(s,[],{actionType:`uncheck`,value:r}),o&&j(o,[]),c.value=[]),i(),a()}}),{mergedClsPrefix:t}},render(){let{options:e,labelField:t,valueField:n}=this.$props;return i(),F(`div`,{class:s(`${this.mergedClsPrefix}-checkbox-group`),role:`group`},[e?(i(),F(v,{key:0},[w(()=>e.map(e=>{let r=e[n];return i(),b(H,{key:r,value:r,disabled:e.disabled,label:e[t]},null,8,[`value`,`disabled`,`label`])}))],64)):(i(),F(v,{key:1},[w(()=>this.$slots.default?.())],64))],2)}});export{H as n,W as t};