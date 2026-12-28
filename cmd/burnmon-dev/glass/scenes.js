/* The 3D scene of Lanes, on the shared base (ZBase). One lane is one session,
   its last 30 minutes run away from you, the robot sits at "now".
   set(list) takes [{st:'need'|'work'|'done'|'idle', m:[30 numbers, oldest first]}]. */
window.ZGlassLanes = function(cv){
  var o = window.ZBase(cv, 34);
  if(!o.ok) return o;
  var T = o.T, S = o.S, C = o.C, M = o.M, K = o.K, mesh = o.mesh, GX = 3.35, MIN = .92, N = 30, MAX = 14;
  o.fogN = 28; o.fogF = 62;
  // Geometry and state materials are made once: a new tick changes heights only.
  var geo = {
    bed: o.slab(2.5, N * MIN + .8, .16, .3), pad: o.slab(2.8, 2.7, .42, .45), desk: o.slab(1.7, .5, .07, .1),
    block: new T.BoxGeometry(1.7, 1, MIN * .72), cap: new T.BoxGeometry(1.72, .06, MIN * .74),
    body: new T.CylinderGeometry(.27, .36, .72, 20), neck: new T.SphereGeometry(.27, 20, 14), head: new T.SphereGeometry(.36, 26, 20),
    face: new T.SphereGeometry(.31, 24, 16), eye: new T.SphereGeometry(.05, 10, 8),
    helmet: new T.SphereGeometry(.385, 26, 14, 0, Math.PI * 2, 0, Math.PI * .46), brim: new T.CylinderGeometry(.47, .47, .035, 26),
    arm: new T.CylinderGeometry(.075, .07, .56, 10), hand: new T.SphereGeometry(.095, 12, 10),
    ring: new T.TorusGeometry(1.75, .085, 14, 72), hit: new T.BoxGeometry(3, 4, 5)
  };
  geo.block.translate(0, .5, 0);
  var mats = {}, hidden = new T.MeshBasicMaterial({visible: false}), eyes = new T.MeshBasicMaterial({color: K('#CFF7FF')});
  function colour(st){ return (o.pal.add ? o.DC : o.LC)[st]; }
  function stateMats(st){
    if(mats[st]) return mats[st];
    var c = K(colour(st));
    return mats[st] = {
      flat: o.tint(new T.MeshBasicMaterial({color: c}), st),
      hat: o.tint(new T.MeshPhysicalMaterial({color: c, emissive: c, roughness: .3, clearcoat: 1, emissiveIntensity: .25}), st),
      screen: o.tint(new T.MeshBasicMaterial({color: c, transparent: true, opacity: .5, side: T.DoubleSide}), st)
    };
  }
  var blocks = new T.InstancedMesh(geo.block, M.top, MAX * N), caps = {}, lanes = [], root = new T.Group(), data = [], m4 = new T.Matrix4();
  blocks.frustumCulled = false; blocks.count = 0; S.add(root, blocks);
  function robot(st){
    var m = stateMats(st), b = new T.Group(), hd = new T.Group();
    b.position.set(0, .36, .35); b.scale.setScalar(1.25); hd.position.set(0, 1.27, 0);
    var face = mesh(geo.face, M.dark, 0, -.02, .13), head = mesh(geo.head, M.shell);
    head.scale.set(1.08, .94, 1); face.scale.set(1, .68, .86);
    var eL = mesh(geo.eye, eyes, -.11, 0, .385), eR = mesh(geo.eye, eyes, .11, 0, .385);
    hd.add(head, face, eL, eR, mesh(geo.helmet, m.hat, 0, .1, -.01), mesh(geo.brim, m.hat, 0, .13, .04));
    function arm(x){ var a = new T.Group(); a.position.set(x, .77, .04); a.add(mesh(geo.arm, M.shell, 0, -.27, 0), mesh(geo.hand, M.dark, 0, -.56, 0)); b.add(a); return a; }
    b.add(mesh(geo.body, M.shell, 0, .5, 0), mesh(geo.neck, M.shell, 0, .86, 0), hd);
    return {b: b, hd: hd, eL: eL, eR: eR, aL: arm(-.36), aR: arm(.36)};
  }
  var screenGeo = new T.PlaneGeometry(1.0, .56);
  function lane(i, st){
    var g = new T.Group(), m = stateMats(st), r = robot(st);
    var sc = mesh(screenGeo, m.screen, 0, 1.34, 1.25); sc.rotation.x = -.12;
    g.add(mesh(geo.bed, M.body, 0, 0, -15 * MIN - 1.6), mesh(geo.pad, M.body, 0, 0, .6), r.b, mesh(geo.desk, M.top, 0, .95, 1.2), sc);
    if(st === 'need') g.add(mesh(geo.ring, m.flat, 0, 2.0, -.7));
    var hit = mesh(geo.hit, hidden, 0, 1.5, 0); hit.userData.i = i; g.add(hit);
    root.add(g);
    return {g: g, r: r, st: st, hit: hit};
  }
  function cap(st){
    if(caps[st]) return caps[st];
    var c = caps[st] = new T.InstancedMesh(geo.cap, stateMats(st).flat, MAX * N);
    c.frustumCulled = false; c.count = 0; S.add(c);
    return c;
  }
  function cx(i){ return (i - (data.length - 1) / 2) * GX; }
  o.set = function(list){
    data = list.slice(0, MAX);
    var max = 1, made = false;
    data.forEach(function(s){ s.m.forEach(function(v){ if(v > max) max = v; }); });
    while(lanes.length > data.length){ root.remove(lanes.pop().g); made = true; }
    data.forEach(function(s, i){
      if(!lanes[i] || lanes[i].st !== s.st){
        if(lanes[i]) root.remove(lanes[i].g);
        lanes[i] = lane(i, s.st); made = true;
      }
      lanes[i].g.position.x = cx(i);
    });
    Object.keys(caps).forEach(function(k){ caps[k].count = 0; });
    var n = 0;
    data.forEach(function(s, i){
      var c = cap(s.st);
      for(var k = 0; k < N; k++){
        var v = s.m[N - 1 - k];
        if(!v) continue;
        var h = Math.max(.04, v / max * 3.6), z = -1.9 - k * MIN;
        m4.makeScale(1, h, 1); m4.setPosition(cx(i), .2, z); blocks.setMatrixAt(n++, m4);
        m4.makeTranslation(cx(i), .2 + h, z); c.setMatrixAt(c.count++, m4);
      }
    });
    blocks.count = n; blocks.instanceMatrix.needsUpdate = true;
    Object.keys(caps).forEach(function(k){ caps[k].instanceMatrix.needsUpdate = true; });
    if(made && o.theme && o.themed) o.theme(o.themed);
    o.dirty = 60;
  };
  o.frame = function(t){
    // Far enough for the height of the lanes and for all of them side by side;
    // the fog moves back with the camera, so many lanes do not fade to black.
    var as = C.aspect, far = Math.max((as < 1.62 ? 1.62 / as : 1) * 1.2, (data.length * GX + 4) / (.61 * as) / 17);
    if(S.fog){ S.fog.near = 28 * far / 1.2; S.fog.far = 62 * far / 1.2; }
    C.position.set(.4, 9.6 * far, 14.6 * far); C.lookAt(.4, .7, -3.2);
    lanes.forEach(function(l, i){
      var r = l.r, u = t + i * 1.37, A = r.aL.rotation, Q = r.aR.rotation, H = r.hd.rotation, blink = (u * .23 % 1) > .965 ? .12 : 1;
      r.eL.scale.y = r.eR.scale.y = l.st === 'idle' ? .4 * blink : blink;
      H.set(0, 0, 0); A.set(-1.15, 0, .12); Q.set(-1.15, 0, -.12);
      if(l.st === 'work'){ A.x = -1.12 + Math.sin(u * 15) * .11; Q.x = -1.12 + Math.cos(u * 13) * .11; H.x = .12; }
      else if(l.st === 'need'){ Q.x = Math.PI + .1; Q.z = -.12 + Math.sin(u * 6) * .3; H.z = Math.sin(u * 3) * .08; }
      else { A.x = Q.x = -.5; H.x = .22; }
    });
  };
  o.at = function(i){ return o.proj(cx(i), data[i] && data[i].st === 'need' ? 4.35 : 3.15, .2); };
  var ray = new T.Raycaster(), p = new T.Vector2();
  o.pick = function(x, y){
    p.set(x / (cv.clientWidth || 1) * 2 - 1, 1 - y / (cv.clientHeight || 1) * 2); ray.setFromCamera(p, C);
    var h = ray.intersectObjects(lanes.map(function(l){ return l.hit; }))[0];
    return h ? h.object.userData.i : -1;
  };
  var end = o.dispose;
  o.dispose = function(){
    Object.keys(geo).forEach(function(k){ geo[k].dispose(); });
    screenGeo.dispose(); end();
  };
  return o;
};
