/* ZND scene base: renderer, light, materials, floor, theme and the frame loop.
   Every scene starts from ZBase(canvas, fov). Colour is state only.

   ZBase returns {ok:false} without WebGL or three.js: show a still picture then.
   Set frame(t) to move the scene, call theme('dark'|'light') once, then start().
   off=true stops the frames. move is false when the system asks for less
   movement: the scene then gets one time value and is drawn only after a change
   (set dirty, or call theme or size). A window without focus is drawn the same
   way.

   view() may name the place in the canvas the lens frames, {x,y,w,h} in CSS
   pixels from the canvas corner: the picture then goes on around that place.
   pane is the place in use, the whole canvas without view; proj counts from its
   corner. */
(()=>{
const PAL={dark:{sky:'#060D18',floor:'#0A1626',grid:'#27456F',body:'#22395E',top:'#33527F',glass:'#8FC4FF',rail:'#5AA8FF',exp:1.15,amb:.55,sun:1.5,add:true},
 light:{sky:'#DCE6F0',floor:'#B2BCCC',grid:'#8FA8C6',body:'#4F76B0',top:'#7FA4DB',glass:'#3A74C8',rail:'#1A54BD',exp:1.0,amb:.62,sun:1.05,add:false}};
const DC={need:'#FF6A63',work:'#F5B445',done:'#6AA5FF',idle:'#8DA2C0',acc:'#3EDCB0'},LC={need:'#D6332B',work:'#D48A00',done:'#2C67D1',idle:'#71839E',acc:'#0B8F6E'};
// at most 30 frames a second
const STEP=1000/30;
const base=(cv,fov)=>{
 const T=window.THREE,o={ok:false};let R;
 if(!T)return o;
 try{R=new T.WebGLRenderer({canvas:cv,antialias:true,powerPreference:'low-power',preserveDrawingBuffer:true})}catch(e){return o}
 const S=new T.Scene(),C=new T.PerspectiveCamera(fov,1,.1,260),pm=new T.PMREMGenerator(R),K=h=>new T.Color(h).convertSRGBToLinear();
 R.outputEncoding=T.sRGBEncoding;R.toneMapping=T.ACESFilmicToneMapping;
 const env=c=>{const k=document.createElement('canvas');k.width=256;k.height=128;const x=k.getContext('2d'),g=x.createLinearGradient(0,0,0,128);
  if(c==='dark'){g.addColorStop(0,'#5E86C4');g.addColorStop(.42,'#1E3354');g.addColorStop(.55,'#0A1626');g.addColorStop(1,'#04080F')}else{g.addColorStop(0,'#FFFFFF');g.addColorStop(.5,'#E3ECF6');g.addColorStop(1,'#A9BBCF')}
  x.fillStyle=g;x.fillRect(0,0,256,128);x.fillStyle='rgba(255,255,255,.95)';x.fillRect(30,16,42,16);x.fillRect(150,24,64,9);if(c==='dark'){x.fillStyle='rgba(62,220,176,.8)';x.fillRect(108,42,18,9)}
  const t=new T.CanvasTexture(k);t.mapping=T.EquirectangularReflectionMapping;t.encoding=T.sRGBEncoding;return pm.fromEquirectangular(t).texture};
 const M={body:new T.MeshStandardMaterial({metalness:.55,roughness:.34}),top:new T.MeshStandardMaterial({metalness:.35,roughness:.42}),
  glass:new T.MeshPhysicalMaterial({metalness:0,roughness:.06,transparent:true,opacity:.2,clearcoat:1,side:T.DoubleSide,depthWrite:false}),
  floor:new T.MeshStandardMaterial({metalness:.5,roughness:.5}),rail:new T.MeshBasicMaterial({}),edge:new T.LineBasicMaterial({transparent:true,opacity:.55}),
  shell:new T.MeshStandardMaterial({color:K('#DCE7F5'),metalness:.25,roughness:.36}),dark:new T.MeshStandardMaterial({color:K('#0B1626'),metalness:.4,roughness:.25})};
 const glowT=(()=>{const k=document.createElement('canvas');k.width=k.height=128;const x=k.getContext('2d'),g=x.createRadialGradient(64,64,0,64,64,64);g.addColorStop(0,'rgba(255,255,255,1)');g.addColorStop(.22,'rgba(255,255,255,.42)');g.addColorStop(1,'rgba(255,255,255,0)');x.fillStyle=g;x.fillRect(0,0,128,128);return new T.CanvasTexture(k)})();
 const glows=[],glow=(c,s,op=.8)=>{const m=new T.SpriteMaterial({map:glowT,color:K(c),transparent:true,opacity:op,depthWrite:false});m.userData.o=op;const kk=Object.keys(DC).find(k=>DC[k]===c);kk&&tint(m,kk);const p=new T.Sprite(m);p.scale.set(s,s,1);glows.push(m);return p};
 const amb=new T.HemisphereLight('#CFE2FF','#0A1626',1),sun=new T.DirectionalLight('#FFFFFF',1);sun.position.set(-9,18,12);S.add(amb,sun,sun.target);
 R.shadowMap.enabled=true;R.shadowMap.type=T.PCFSoftShadowMap;sun.shadow.mapSize.set(2048,2048);sun.shadow.bias=-.0006;sun.shadow.normalBias=.03;{const c=sun.shadow.camera;c.left=-26;c.right=26;c.top=30;c.bottom=-30;c.near=1;c.far=90}
 const tints=[],tint=(m,k)=>{tints.push([m,k]);return m};
 const slab=(w,d,h,r=.5)=>{const s=new T.Shape(),a=w/2,b=d/2;s.moveTo(-a+r,-b);s.lineTo(a-r,-b);s.quadraticCurveTo(a,-b,a,-b+r);s.lineTo(a,b-r);s.quadraticCurveTo(a,b,a-r,b);s.lineTo(-a+r,b);s.quadraticCurveTo(-a,b,-a,b-r);s.lineTo(-a,-b+r);s.quadraticCurveTo(-a,-b,-a+r,-b);
  const g=new T.ExtrudeGeometry(s,{depth:h,bevelEnabled:true,bevelSize:.05,bevelThickness:.05,bevelSegments:2,curveSegments:8});g.rotateX(-Math.PI/2);return g};
 const mesh=(g,m,x=0,y=0,z=0)=>{const q=new T.Mesh(g,m);q.position.set(x,y,z);return q};
 const floor=mesh(new T.PlaneGeometry(240,260),M.floor,0,-.06,-60);floor.rotation.x=-Math.PI/2;S.add(floor);
 const stars=(()=>{const n=420,a=new Float32Array(n*3);for(let i=0;i<n;i++){const t=i*2.399,r=60+((i*37)%60);a[i*3]=Math.cos(t)*r;a[i*3+1]=10+((i*53)%400)/8;a[i*3+2]=-Math.abs(Math.sin(t)*r)-40}const g=new T.BufferGeometry();g.setAttribute('position',new T.BufferAttribute(a,3));return new T.Points(g,new T.PointsMaterial({color:'#BFD6FF',size:.2,transparent:true,opacity:.6}))})();S.add(stars);
 const less=matchMedia('(prefers-reduced-motion: reduce)');
 const envs={};
 let grid,run=false,dead=false,next=0,last=0,ema=STEP,low=0,seen=0,still=0;
 Object.assign(o,{ok:true,DC,LC,T,R,S,C,K,M,glow,slab,mesh,tint,sun,pal:PAL.dark,move:!less.matches,off:false,fogN:30,fogF:95,frame:()=>{}});
 o.theme=t=>{const pal=o.pal=PAL[t]||PAL.dark;S.background=pal.add?K(pal.sky):new T.Color(pal.sky);S.fog=new T.Fog(0,o.fogN,o.fogF);S.fog.color.copy(pal.add?K(pal.sky):new T.Color(pal.sky));S.environment=envs[t]||(envs[t]=env(t));
  M.floor.color.copy(K(pal.floor));M.body.color.copy(K(pal.body));M.top.color.copy(K(pal.top));M.glass.color.copy(K(pal.glass));M.glass.opacity=t==='dark'?.2:.3;M.edge.opacity=t==='dark'?.55:.95;M.shell.color.copy(K(t==='dark'?'#DCE7F5':'#FBFDFF'));M.dark.color.copy(K(t==='dark'?'#0B1626':'#10223C'));M.rail.color.copy(K(pal.rail));M.edge.color.copy(K(pal.rail));
  if(grid){S.remove(grid);grid.geometry.dispose();grid.material.dispose()}grid=new T.GridHelper(260,130,K(pal.grid),K(pal.grid));grid.material.transparent=true;grid.material.opacity=t==='dark'?.26:.5;grid.position.set(0,-.04,-60);S.add(grid);
  amb.intensity=pal.amb;sun.intensity=pal.sun;R.toneMappingExposure=pal.exp;stars.visible=t==='dark';
  glows.forEach(m=>{m.blending=pal.add?T.AdditiveBlending:T.NormalBlending;m.opacity=m.userData.o*(pal.add?1:.7);m.needsUpdate=true});
  const lc=!pal.add,cs=lc?LC:DC;tints.forEach(([m,k])=>{m.color.copy(K(cs[k]));m.emissive&&m.emissive.copy(K(cs[k]))});
  // by day: true colours and real shadows. By night: film colours, and the light comes from the things themselves
  R.toneMapping=lc?T.NoToneMapping:T.ACESFilmicToneMapping;sun.castShadow=lc;floor.receiveShadow=lc;S.traverse(q=>{if(!q.isMesh)return;const m=q.material;if(q!==floor){q.castShadow=lc&&!m.transparent&&m.visible!==false&&!q.userData.flat;q.receiveShadow=lc&&!!m.isMeshStandardMaterial}m.needsUpdate=true});
  o.paint&&o.paint();o.dirty=60};
 o.view=null;o.pane={x:0,y:0,w:1,h:1};
 let framed='';
 // puts the lens on its place; true when the place or the canvas changed
 o.lens=()=>{const w=cv.clientWidth||1,h=cv.clientHeight||1,v=o.view&&o.view(),p=v||{x:0,y:0,w,h},key=[w,h,p.x,p.y,p.w,p.h].join();
  if(key===framed)return false;
  framed=key;o.pane=p;C.aspect=p.w/p.h;
  if(v)C.setViewOffset(p.w,p.h,-p.x,-p.y,w,h);else{C.view=null;C.updateProjectionMatrix()}
  return true};
 o.size=()=>{const w=cv.clientWidth||1,h=cv.clientHeight||1;R.setPixelRatio(low?.6:Math.min(devicePixelRatio||1,w*h>2.4e6?1:1.5));R.setSize(w,h,false);framed='';o.lens();o.dirty=60};
 // The mouse over the canvas turns the picture a little around the point the
 // camera looks at: at most 2.5 degrees sideways and 2 up or down. It is laid
 // over the camera the scene placed and taken off before the next frame, so a
 // scene never reads its own turn back.
 const aim=new T.Vector3(),lookAt=C.lookAt.bind(C),kept={p:new T.Vector3(),q:new T.Quaternion()},ball=new T.Spherical(),DEG=Math.PI/180;
 C.lookAt=(x,y,z)=>{x&&x.isVector3?aim.copy(x):aim.set(x,y,z);lookAt(aim.x,aim.y,aim.z)};
 let mx=0,my=0,tx=0,ty=0,turned=false,then=0;
 const untilt=()=>{if(turned){C.position.copy(kept.p);C.quaternion.copy(kept.q);C.updateMatrixWorld();turned=false}};
 const tilt=t=>{const k=1-Math.exp(-Math.min(200,t-then)/85);then=t;tx+=(mx-tx)*k;ty+=(my-ty)*k;
  if(Math.abs(mx-tx)<.002)tx=mx;if(Math.abs(my-ty)<.002)ty=my;
  if(!tx&&!ty)return;
  kept.p.copy(C.position);kept.q.copy(C.quaternion);turned=true;
  ball.setFromVector3(C.position.sub(aim));ball.theta+=tx*5*DEG;ball.phi-=ty*4*DEG;C.position.setFromSpherical(ball).add(aim);lookAt(aim.x,aim.y,aim.z);C.updateMatrixWorld()};
 const leave=()=>{mx=my=0};
 const point=e=>{const b=cv.getBoundingClientRect(),x=(e.clientX-b.left)/(b.width||1)-.5,y=(e.clientY-b.top)/(b.height||1)-.5;
  if(Math.abs(x)>.5||Math.abs(y)>.5)leave();else{mx=x;my=y}};
 addEventListener('pointermove',point);document.documentElement.addEventListener('pointerleave',leave);
 const v=new T.Vector3();o.proj=(x,y,z)=>{v.set(x,y,z).project(C);return[(v.x+1)/2*(cv.clientWidth||1)-o.pane.x,(1-v.y)/2*(cv.clientHeight||1)-o.pane.y,v.z<1]};
 const ro=new ResizeObserver(o.size);ro.observe(cv);
 const draw=()=>{R.render(S,C);o.onframe&&o.onframe()};
 // a still picture: let the scene settle on one time value, then draw it once
 const settle=()=>{untilt();tx=ty=0;for(let i=0;i<90;i++)o.frame(still);draw()};
 // only the window in front moves: one without focus keeps one still picture
 let front=document.hasFocus();
 const blur=()=>{front=false;o.dirty=1},focus=()=>{front=true;o.dirty=60};
 addEventListener('blur',blur);addEventListener('focus',focus);
 if(!front)o.dirty=1;
 const loop=t=>{if(dead)return;requestAnimationFrame(loop);if(document.hidden||o.off||t<next-1)return;
  // the next frame is due one step after this one was due, so the rate holds on
  // any screen; after a pause the count starts again from now
  next=t-next<STEP?next+STEP:t+STEP;
  // the place of the lens can move while the canvas keeps its size
  if(o.view&&o.lens())o.dirty=Math.max(o.dirty||0,1);
  if(!o.move||!front){if(o.dirty>0){o.dirty=0;settle()}last=0;return}
  if(o.dirty>0)o.dirty--;
  // a slow computer gets a coarser picture
  if(last&&t-last<900){ema+=(t-last-ema)*.06;if(++seen>50&&ema>70&&!low){low=1;o.size()}}last=t;still=t/1000;untilt();o.frame(still);tilt(t);draw()};
 const motion=()=>{o.move=!less.matches;o.dirty=60};less.addEventListener('change',motion);
 // sized before the first frame: a slow computer draws it before the observer reports
 o.start=()=>{if(!run){run=true;o.size();requestAnimationFrame(loop)}};o.once=t=>{o.size();for(let i=0;i<90;i++)o.frame(t);R.render(S,C)};
 o.dispose=()=>{dead=true;removeEventListener('blur',blur);removeEventListener('focus',focus);ro.disconnect();less.removeEventListener('change',motion);removeEventListener('pointermove',point);document.documentElement.removeEventListener('pointerleave',leave);R.dispose();R.forceContextLoss()};return o};
window.ZBase=base;
})();
