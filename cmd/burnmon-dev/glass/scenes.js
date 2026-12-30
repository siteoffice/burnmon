/* The 3D scenes of Lanes and Crew, on the shared base (ZBase). Both use one
   robot. Colour is state only: need, work, done or idle. */
(function(){
/* The parts of a robot and its desk. Geometry and state materials are made once,
   so a new tick never adds to the graphics memory. */
function kit(o){
  var T = o.T, C = o.C, K = o.K, M = o.M, mesh = o.mesh;
  var geo = {
    pad: o.slab(2.8, 2.7, .42, .45), desk: o.slab(1.7, .5, .07, .1), screen: new T.PlaneGeometry(1.0, .56),
    body: new T.CylinderGeometry(.27, .36, .72, 20), neck: new T.SphereGeometry(.27, 20, 14), head: new T.SphereGeometry(.36, 26, 20),
    face: new T.SphereGeometry(.31, 24, 16), eye: new T.SphereGeometry(.05, 10, 8),
    helmet: new T.SphereGeometry(.385, 26, 14, 0, Math.PI * 2, 0, Math.PI * .46), brim: new T.CylinderGeometry(.47, .47, .035, 26),
    arm: new T.CylinderGeometry(.075, .07, .56, 10), hand: new T.SphereGeometry(.095, 12, 10),
    ring: new T.TorusGeometry(1.75, .085, 14, 72)
  };
  var mats = {}, eyes = new T.MeshBasicMaterial({color: K('#CFF7FF')});
  var hidden = new T.MeshBasicMaterial({visible: false});
  function stateMats(st){
    if(mats[st]) return mats[st];
    var c = K((o.pal.add ? o.DC : o.LC)[st]);
    return mats[st] = {
      flat: o.tint(new T.MeshBasicMaterial({color: c}), st),
      line: o.tint(new T.LineBasicMaterial({color: c}), st),
      hat: o.tint(new T.MeshPhysicalMaterial({color: c, emissive: c, roughness: .3, clearcoat: 1, emissiveIntensity: .25}), st),
      screen: o.tint(new T.MeshBasicMaterial({color: c, transparent: true, opacity: .5, side: T.DoubleSide}), st)
    };
  }
  function robot(st){
    var m = stateMats(st), b = new T.Group(), hd = new T.Group();
    hd.position.set(0, 1.27, 0);
    var face = mesh(geo.face, M.dark, 0, -.02, .13), head = mesh(geo.head, M.shell);
    head.scale.set(1.08, .94, 1); face.scale.set(1, .68, .86);
    var eL = mesh(geo.eye, eyes, -.11, 0, .385), eR = mesh(geo.eye, eyes, .11, 0, .385);
    hd.add(head, face, eL, eR, mesh(geo.helmet, m.hat, 0, .1, -.01), mesh(geo.brim, m.hat, 0, .13, .04));
    function arm(x){ var a = new T.Group(); a.position.set(x, .77, .04); a.add(mesh(geo.arm, M.shell, 0, -.27, 0), mesh(geo.hand, M.dark, 0, -.56, 0)); b.add(a); return a; }
    b.add(mesh(geo.body, M.shell, 0, .5, 0), mesh(geo.neck, M.shell, 0, .86, 0), hd);
    return {b: b, hd: hd, eL: eL, eR: eR, aL: arm(-.36), aR: arm(.36), st: st};
  }
  // Working types, needing waves, the rest sits still.
  function pose(r, u){
    var A = r.aL.rotation, Q = r.aR.rotation, H = r.hd.rotation, blink = (u * .23 % 1) > .965 ? .12 : 1;
    r.eL.scale.y = r.eR.scale.y = r.st === 'idle' ? .4 * blink : blink;
    H.set(0, 0, 0); A.set(-1.15, 0, .12); Q.set(-1.15, 0, -.12);
    if(r.st === 'work'){ A.x = -1.12 + Math.sin(u * 15) * .11; Q.x = -1.12 + Math.cos(u * 13) * .11; H.x = .12; }
    else if(r.st === 'need'){ Q.x = Math.PI + .1; Q.z = -.12 + Math.sin(u * 6) * .3; H.z = Math.sin(u * 3) * .08; }
    else { A.x = Q.x = -.5; H.x = .22; }
  }
  var ray = new T.Raycaster(), p = new T.Vector2();
  function pick(cv, x, y, hits){
    p.set(x / (cv.clientWidth || 1) * 2 - 1, 1 - y / (cv.clientHeight || 1) * 2); ray.setFromCamera(p, C);
    var h = ray.intersectObjects(hits)[0];
    return h ? h.object.userData.i : -1;
  }
  // Every geometry the scene made goes with it.
  function ends(){
    var end = o.dispose;
    o.dispose = function(){
      Object.keys(geo).forEach(function(k){ geo[k].dispose(); });
      end();
    };
  }
  return {geo: geo, hidden: hidden, stateMats: stateMats, robot: robot, pose: pose, pick: pick, ends: ends};
}

/* Lanes: one lane is one session, its last 30 minutes run away from you, the
   robot sits at "now". set(list) takes [{st, m:[30 numbers, oldest first]}]. */
window.ZGlassLanes = function(cv){
  var o = window.ZBase(cv, 34);
  if(!o.ok) return o;
  var T = o.T, S = o.S, C = o.C, M = o.M, mesh = o.mesh, NEAR = 3.35, GX = NEAR, MIN = .92, N = 30, MAX = 14;
  o.fogN = 28; o.fogF = 62;
  var k = kit(o), geo = k.geo;
  geo.bed = o.slab(2.5, N * MIN + .8, .16, .3);
  geo.block = new T.BoxGeometry(1.7, 1, MIN * .72);
  geo.cap = new T.BoxGeometry(1.72, .06, MIN * .74);
  geo.hit = new T.BoxGeometry(3, 4, 5);
  geo.block.translate(0, .5, 0);
  var blocks = new T.InstancedMesh(geo.block, M.top, MAX * N), caps = {}, lanes = [], root = new T.Group(), data = [], m4 = new T.Matrix4();
  blocks.frustumCulled = false; blocks.count = 0; S.add(root, blocks);
  function lane(i, st){
    var g = new T.Group(), m = k.stateMats(st), r = k.robot(st);
    r.b.position.set(0, .36, .35); r.b.scale.setScalar(1.25);
    var sc = mesh(geo.screen, m.screen, 0, 1.34, 1.25); sc.rotation.x = -.12;
    g.add(mesh(geo.bed, M.body, 0, 0, -15 * MIN - 1.6), mesh(geo.pad, M.body, 0, 0, .6), r.b, mesh(geo.desk, M.top, 0, .95, 1.2), sc);
    if(st === 'need') g.add(mesh(geo.ring, m.flat, 0, 2.0, -.7));
    var hit = mesh(geo.hit, k.hidden, 0, 1.5, 0); hit.userData.i = i; g.add(hit);
    root.add(g);
    return {g: g, r: r, st: st, hit: hit};
  }
  function cap(st){
    if(caps[st]) return caps[st];
    var c = caps[st] = new T.InstancedMesh(geo.cap, k.stateMats(st).flat, MAX * N);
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
    Object.keys(caps).forEach(function(key){ caps[key].count = 0; });
    var n = 0;
    data.forEach(function(s, i){
      var c = cap(s.st);
      for(var j = 0; j < N; j++){
        var v = s.m[N - 1 - j];
        if(!v) continue;
        var h = Math.max(.04, v / max * 3.6), z = -1.9 - j * MIN;
        m4.makeScale(1, h, 1); m4.setPosition(cx(i), .2, z); blocks.setMatrixAt(n++, m4);
        m4.makeTranslation(cx(i), .2 + h, z); c.setMatrixAt(c.count++, m4);
      }
    });
    blocks.count = n; blocks.instanceMatrix.needsUpdate = true;
    Object.keys(caps).forEach(function(key){ caps[key].instanceMatrix.needsUpdate = true; });
    if(made && o.themed) o.theme(o.themed);
    o.dirty = 60;
  };
  o.frame = function(t){
    // Far enough for the height of the lanes and for all of them side by side;
    // the fog moves back with the camera, so many lanes do not fade to black.
    var as = C.aspect, close = (as < 1.62 ? 1.62 / as : 1) * 1.2;
    // A wide picture has room beside the lanes: they stand further apart, up to
    // twice as far, so the names over them are not cut.
    var gap = Math.min(2 * NEAR, Math.max(NEAR, (close * 17 * .61 * as - 4) / (data.length || 1)));
    if(Math.abs(gap - GX) > .01){ GX = gap; o.set(data); }
    var far = Math.max(close, (data.length * GX + 4) / (.61 * as) / 17);
    if(S.fog){ S.fog.near = 28 * far / 1.2; S.fog.far = 62 * far / 1.2; }
    C.position.set(.4, 9.6 * far, 14.6 * far); C.lookAt(.4, .7, -3.2);
    lanes.forEach(function(l, i){ k.pose(l.r, t + i * 1.37); });
  };
  o.at = function(i){ return o.proj(cx(i), data[i] && data[i].st === 'need' ? 4.35 : 3.15, .2); };
  // The pixels between two lanes at the robots, and the floor of lane i from
  // just behind its desk to far back: where a name lies when it has no room above.
  o.spacing = function(){ return data.length > 1 ? Math.abs(o.proj(cx(1), .4, .35)[0] - o.proj(cx(0), .4, .35)[0]) : Infinity; };
  o.floor = function(i){ return [o.proj(cx(i), .3, -1.6), o.proj(cx(i), .3, -26)]; };
  o.pick = function(x, y){ return k.pick(cv, x, y, lanes.map(function(l){ return l.hit; })); };
  k.ends();
  return o;
};

/* Crew: one glass box per project, a robot per session, small robots for its
   helpers. set(boxes) takes [{robots:[{st, h:[st]}]}]. at(i) is the place above
   robot i, counted over all boxes; boxAt(b) is the front edge of box b. */
window.ZGlassCrew = function(cv){
  var o = window.ZBase(cv, 30);
  if(!o.ok) return o;
  var T = o.T, S = o.S, C = o.C, M = o.M, mesh = o.mesh, SLOT = 2.3, D = 6.2, H = 3.0;
  var k = kit(o), geo = k.geo, wide = {};
  var root = new T.Group(), robots = [], places = [], fronts = [], data = [], sig = '', width = 6, cols = 1, spread = 0, solved = '';
  S.add(root);
  // One set of box shapes per width, kept for the life of the scene.
  function shapes(n){
    if(wide[n]) return wide[n];
    var W = n * SLOT + .6;
    geo['floor' + n] = o.slab(W, D, .36, .5);
    geo['walls' + n] = new T.BoxGeometry(W - .5, H, D - .5);
    geo['edges' + n] = new T.EdgesGeometry(geo['walls' + n]);
    geo['hit' + n] = new T.BoxGeometry(SLOT - .2, H, D - .6);
    return wide[n] = {W: W, floor: geo['floor' + n], walls: geo['walls' + n], edges: geo['edges' + n], hit: geo['hit' + n]};
  }
  function build(){
    while(root.children.length) root.remove(root.children[0]);
    robots = []; places = []; fronts = [];
    var most = 2;
    data.forEach(function(b){ most = Math.max(most, b.robots.length); });
    var sh = shapes(most), rows = Math.ceil(data.length / cols) || 1;
    width = sh.W;
    data.forEach(function(box, i){
      var g = new T.Group(), gx = (i % cols - (Math.min(cols, data.length) - 1) / 2) * (width + .8), gz = (Math.floor(i / cols) - (rows - 1) / 2) * (D + gap(rows));
      g.position.set(gx, 0, gz);
      var need = box.robots.some(function(r){ return r.st === 'need'; });
      var walls = mesh(sh.walls, M.glass, 0, .4 + H / 2, 0), edges = new T.LineSegments(sh.edges, need ? k.stateMats('need').line : M.edge);
      walls.renderOrder = 2; edges.position.y = .4 + H / 2;
      g.add(mesh(sh.floor, M.body), walls, edges);
      box.robots.forEach(function(s, j){
        var x = (j - (box.robots.length - 1) / 2) * SLOT, m = k.stateMats(s.st), r = k.robot(s.st), idx = places.length;
        r.b.position.set(x, .4, -.95); r.b.scale.setScalar(1.15);
        var sc = mesh(geo.screen, m.screen, x, 1.34, .1); sc.rotation.x = -.12;
        g.add(r.b, mesh(geo.desk, M.top, x, .95, .05), sc);
        if(s.st === 'need'){ var ring = mesh(geo.ring, m.flat, x, 1.9, -1.7); ring.scale.setScalar(.62); g.add(ring); }
        robots.push(r);
        s.h.forEach(function(st, n){
          var p = k.robot(st);
          p.b.position.set(x + (n % 3 - 1) * .68, .4, 1.25 + Math.floor(n / 3) * .95); p.b.scale.setScalar(.5);
          g.add(p.b); robots.push(p);
        });
        var hit = mesh(sh.hit, k.hidden, x, .4 + H / 2, 0); hit.userData.i = idx; hit.userData.flat = true; g.add(hit);
        places.push({x: gx + x, z: gz - .95, hit: hit, r: Math.floor(i / cols)});
      });
      fronts.push({x: gx, z: gz + D / 2});
      root.add(g);
    });
    if(o.themed) o.theme(o.themed);
  }
  // Room between the boxes, front to back. More rows need more than one does.
  function gap(rows){ return rows > 1 ? spread || 6.2 : 1.6; }
  // How far the camera must be for n boxes in c columns.
  function fit(as, c, n, w){
    var rows = Math.ceil(n / c), across = c * (w + .8), deep = rows * (D + gap(rows)) * .62 + H;
    return Math.max(across / (.536 * as), deep / .536);
  }
  o.set = function(list){
    data = list;
    // 2 to 7 columns: the number that lets the camera come closest.
    var as = (cv.clientWidth || 800) / (cv.clientHeight || 500), most = 2;
    list.forEach(function(b){ most = Math.max(most, b.robots.length); });
    cols = 1;
    var best = Infinity;
    for(var c = Math.min(2, list.length); c <= Math.min(7, list.length); c++){
      var f = fit(as, c, list.length, most * SLOT + .6);
      if(f < best){ best = f; cols = c; }
    }
    var next = JSON.stringify([cols, list]);
    if(next !== sig){ sig = next; spread = 0; build(); }
    o.dirty = 60;
  };
  function aim(rows){
    var far = fit(C.aspect, cols, data.length || 1, width) * (rows > 1 ? 1.2 : 1.05);
    // The front of a box is nearer than its middle and looks wider: step back
    // until every corner and every name is inside the picture.
    for(var n = 0; n < 40; n++){
      C.position.set(0, far * .62, far * .785); C.lookAt(0, .3, rows > 1 ? 1.5 : .5); C.updateMatrixWorld();
      if(!outside(4, 28, 36)) break;
      far *= 1.05;
    }
    if(S.fog){ S.fog.near = far * .9; S.fog.far = far * 2.2; }
  }
  // True when each row's box names end above the robot names of the row in front.
  function clear(){
    var low = {}, high = {};
    fronts.forEach(function(f, i){ var r = Math.floor(i / cols); low[r] = Math.max(low[r] || 0, o.proj(f.x, .2, f.z)[1] + 26); });
    places.forEach(function(p){ var r = p.r, y = o.proj(p.x, 3.3, p.z)[1] - 28; if(high[r] === undefined || y < high[r]) high[r] = y; });
    return Object.keys(high).every(function(r){ return +r === 0 || low[r - 1] <= high[r]; });
  }
  // True when two boxes side by side are closer than a box name is wide (48 px).
  function cramped(){
    return cols > 1 && fronts.length > 1 && Math.abs(o.proj(fronts[1].x, .2, fronts[1].z)[0] - o.proj(fronts[0].x, .2, fronts[0].z)[0]) < 50;
  }
  // Moves the rows apart until no name lies over another. A picture too small
  // for that is "crowded": the page then shows the flat crew.
  function solve(){
    var rows = Math.ceil(data.length / cols) || 1;
    spread = 0;
    for(var n = 0; n < 8; n++){
      build(); aim(rows);
      o.crowded = cramped() || rows > 1 && !clear();
      if(!o.crowded) break;
      spread = gap(rows) * 1.2;
    }
  }
  o.frame = function(t){
    var key = sig + cv.clientWidth + 'x' + cv.clientHeight;
    if(key !== solved){ solved = key; solve(); }
    else aim(Math.ceil(data.length / cols) || 1);
    robots.forEach(function(r, i){ k.pose(r, t + i * 1.37); });
  };
  // How many box corners and name places are nearer to an edge than the room given.
  function outside(side, top, bottom){
    var w = cv.clientWidth || 1, h = cv.clientHeight || 1, count = 0;
    function test(x, y, z, t, b){ var p = o.proj(x, y, z); if(p[0] < side || p[0] > w - side || p[1] < t || p[1] > h - b) count++; }
    fronts.forEach(function(f){
      [-width / 2, width / 2].forEach(function(dx){
        [0, .4 + H].forEach(function(y){ test(f.x + dx, y, f.z, side, side); test(f.x + dx, y, f.z - D, side, side); });
      });
      test(f.x, .2, f.z, side, bottom);
    });
    places.forEach(function(p){ test(p.x, 3.3, p.z, top, side); });
    return count;
  }
  o.outside = function(){ return outside(0, 0, 0); };
  o.at = function(i){ var p = places[i]; return p ? o.proj(p.x, 3.3, p.z) : [0, 0, false]; };
  o.boxAt = function(i){ var p = fronts[i]; return p ? o.proj(p.x, .2, p.z) : [0, 0, false]; };
  o.slots = function(){ return Math.round((width - .6) / SLOT); };
  o.boxWidth = function(){
    if(fronts.length < 1) return 0;
    return Math.abs(o.proj(fronts[0].x + width / 2, .2, fronts[0].z)[0] - o.proj(fronts[0].x - width / 2, .2, fronts[0].z)[0]);
  };
  o.pick = function(x, y){ return k.pick(cv, x, y, places.map(function(p){ return p.hit; })); };
  k.ends();
  return o;
};
})();
