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
    ring: new T.TorusGeometry(1.8, .1, 14, 72)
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
    b.name = 'robot';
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
    p.set((x + o.pane.x) / (cv.clientWidth || 1) * 2 - 1, 1 - (y + o.pane.y) / (cv.clientHeight || 1) * 2); ray.setFromCamera(p, C);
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
   robot sits at "now". set(list) takes [{st, m:[30 numbers, oldest first]}].
   Under five sessions the other lanes stand empty. bare leaves the floor alone. */
window.ZGlassLanes = function(cv){
  var o = window.ZBase(cv, 30);
  if(!o.ok) return o;
  var T = o.T, S = o.S, C = o.C, M = o.M, K = o.K, mesh = o.mesh, NEAR = 3.35, FAR = 4.2, GX = FAR, MIN = .92, N = 30, MAX = 14, LEAST = 5, LONG = N * MIN + .8;
  var END = -15 * MIN - 1.6 - LONG / 2;
  var k = kit(o), geo = k.geo;
  // The light edge around a rounded slab, at its top.
  function outline(w, d, h, r){
    var s = new T.Shape(), a = w / 2, b = d / 2;
    s.moveTo(-a + r, -b); s.lineTo(a - r, -b); s.quadraticCurveTo(a, -b, a, -b + r); s.lineTo(a, b - r); s.quadraticCurveTo(a, b, a - r, b);
    s.lineTo(-a + r, b); s.quadraticCurveTo(-a, b, -a, b - r); s.lineTo(-a, -b + r); s.quadraticCurveTo(-a, -b, -a + r, -b);
    return new T.BufferGeometry().setFromPoints(s.getPoints(6).map(function(p){ return new T.Vector3(p.x, h + .06, p.y); }));
  }
  geo.bed = o.slab(2.5, LONG, .16, .3);
  geo.bedEdge = outline(2.5, LONG, .16, .3);
  geo.padEdge = outline(2.8, 2.7, .42, .45);
  geo.block = new T.BoxGeometry(1.7, 1, MIN * .72);
  geo.cap = new T.BoxGeometry(1.72, .06, MIN * .74);
  geo.hit = new T.BoxGeometry(3, 4, 5);
  geo.outer = new T.TorusGeometry(2.05, .16, 14, 72);
  geo.ball = new T.SphereGeometry(.16, 14, 10);
  geo.minute = new T.BufferGeometry().setFromPoints([new T.Vector3(-.5, 0, 0), new T.Vector3(.5, 0, 0)]);
  geo.block.translate(0, .5, 0);
  // The curve of the total: a see-through wall with a line on top, one point a minute.
  geo.wall = new T.BufferGeometry(); geo.wall.setAttribute('position', new T.BufferAttribute(new Float32Array(N * 6), 3));
  var ix = [];
  for(var w = 0; w < N - 1; w++) ix.push(w * 2, w * 2 + 1, w * 2 + 2, w * 2 + 1, w * 2 + 3, w * 2 + 2);
  geo.wall.setIndex(ix);
  geo.crest = new T.BufferGeometry(); geo.crest.setAttribute('position', new T.BufferAttribute(new Float32Array(N * 3), 3));
  var wallMat = new T.MeshBasicMaterial({transparent: true, opacity: .3, side: T.DoubleSide, depthWrite: false});
  var crestMat = new T.LineBasicMaterial({color: K('#8FC4FF')}), minuteMat = new T.LineBasicMaterial({transparent: true, opacity: .6});
  var emptyMat = new T.MeshStandardMaterial({metalness: .55, roughness: .34, transparent: true, opacity: .35});
  var emptyEdge = new T.LineBasicMaterial({transparent: true, opacity: .2});
  var blocks = new T.InstancedMesh(geo.block, M.top, MAX * N), caps = {}, lanes = [], made = {}, root = new T.Group(), data = [], m4 = new T.Matrix4();
  var curve = new T.Group(), crest = new T.Line(geo.crest, crestMat), minutes = [10, 20, 30].map(function(min){
    var line = new T.Line(geo.minute, minuteMat); line.name = 'minute'; line.position.set(0, .22, -min * MIN); root.add(line); return line;
  });
  var wall = new T.Mesh(geo.wall, wallMat);
  wall.frustumCulled = crest.frustumCulled = false; wall.userData.flat = true;
  curve.name = 'curve'; curve.add(wall, crest); root.add(curve);
  blocks.frustumCulled = false; blocks.count = 0; S.add(root); root.add(blocks);
  o.paint = function(){
    wallMat.color.copy(M.rail.color); minuteMat.color.copy(M.rail.color); emptyMat.color.copy(M.body.color); emptyEdge.color.copy(M.edge.color);
  };
  function bed(g, body, edge){
    var far = -15 * MIN - 1.6, a = new T.LineLoop(geo.bedEdge, edge), b = new T.LineLoop(geo.padEdge, edge);
    a.position.z = far; b.position.z = .6;
    g.add(mesh(geo.bed, body, 0, 0, far), mesh(geo.pad, body, 0, 0, .6), a, b);
  }
  // A lane is made once per place and state and kept, so a tick adds nothing.
  function lane(i, st){
    var key = i + ' ' + st;
    if(made[key]) return made[key];
    var g = new T.Group(), l = made[key] = {g: g, st: st, r: null, hit: null, rings: []};
    g.name = 'lane'; g.userData.st = st; g.userData.empty = !st;
    if(!st){ bed(g, emptyMat, emptyEdge); return l; }
    var m = k.stateMats(st), r = l.r = k.robot(st);
    bed(g, M.body, M.edge);
    r.b.position.set(0, .36, .35); r.b.scale.setScalar(1.25);
    var sc = mesh(geo.screen, m.screen, 0, 1.34, 1.25); sc.rotation.x = -.12;
    g.add(r.b, mesh(geo.desk, M.top, 0, .95, 1.2), sc);
    var halo = function(size, op, x, y, z){ var s = o.glow(o.DC[st], size, op); s.position.set(x, y, z); g.add(s); };
    if(st === 'need'){
      [mesh(geo.outer, M.top, 0, 2.0, -.75), mesh(geo.ring, m.flat, 0, 2.0, -.7)].forEach(function(ring){ ring.name = 'ring'; l.rings.push(ring); g.add(ring); });
      halo(5.2, .55, 0, 2.0, -.7);
    }
    if(st === 'work'){
      halo(4.5, .35, 0, 1.6, .35);
      [-3, -9, -15, -21].forEach(function(z){ g.add(mesh(geo.ball, m.flat, 1.55, .45, z)); halo(1.4, .8, 1.55, .45, z); });
    }
    l.hit = mesh(geo.hit, k.hidden, 0, 1.5, 0); l.hit.userData.i = i; g.add(l.hit);
    return l;
  }
  function cap(st){
    if(caps[st]) return caps[st];
    var c = caps[st] = new T.InstancedMesh(geo.cap, k.stateMats(st).flat, MAX * N);
    c.frustumCulled = false; c.count = 0; root.add(c);
    return c;
  }
  function count(){ return Math.max(LEAST, data.length); }
  function cx(i){ return (i - (count() - 1) / 2) * GX; }
  o.set = function(list){
    data = list.slice(0, MAX);
    var max = 1, changed = false, total = [], top = 0;
    data.forEach(function(s){ s.m.forEach(function(v){ if(v > max) max = v; }); });
    for(var i = 0; i < count(); i++){
      var l = lane(i, data[i] ? data[i].st : '');
      if(lanes[i] !== l){
        if(lanes[i]) root.remove(lanes[i].g);
        lanes[i] = l; root.add(l.g); changed = true;
      }
      l.g.position.x = cx(i);
    }
    while(lanes.length > count()){ root.remove(lanes.pop().g); changed = true; }
    Object.keys(caps).forEach(function(key){ caps[key].count = 0; });
    var n = 0;
    data.forEach(function(s, i){
      var c = cap(s.st);
      for(var j = 0; j < N; j++){
        var v = s.m[N - 1 - j];
        total[j] = (total[j] || 0) + (v || 0);
        if(!v) continue;
        var h = Math.max(.04, v / max * 3.6), z = -1.9 - j * MIN;
        m4.makeScale(1, h, 1); m4.setPosition(cx(i), .2, z); blocks.setMatrixAt(n++, m4);
        m4.makeTranslation(cx(i), .2 + h, z); c.setMatrixAt(c.count++, m4);
      }
    });
    blocks.count = n; blocks.instanceMatrix.needsUpdate = true;
    Object.keys(caps).forEach(function(key){ caps[key].instanceMatrix.needsUpdate = true; });
    total.forEach(function(v){ if(v > top) top = v; });
    curve.visible = top > 0;
    var at = cx(count() - 1) + 3, a = geo.wall.attributes.position, c = geo.crest.attributes.position;
    for(var m = 0; m < N; m++){
      var y = .2 + (top ? (total[m] || 0) / top * 2.4 : 0), z = -1.9 - m * MIN;
      a.setXYZ(m * 2, at, 0, z); a.setXYZ(m * 2 + 1, at, y, z); c.setXYZ(m, at, y, z);
    }
    a.needsUpdate = c.needsUpdate = true;
    var left = cx(0) - 1.5, right = at + .3;
    minutes.forEach(function(line){ line.scale.x = right - left; line.position.x = (left + right) / 2; });
    if(changed && o.themed) o.theme(o.themed);
    o.dirty = 60;
  };
  o.frame = function(t){
    root.visible = !o.bare;
    // The lanes stand apart as far as the picture is wide; the camera steps back
    // only when they do not fit side by side.
    var as = C.aspect, n = count(), wide = 13 * as;
    var gap = Math.min(FAR, Math.max(NEAR, (wide - 4.7) / (n - 1)));
    if(Math.abs(gap - GX) > .01){ GX = gap; o.set(data); }
    var far = Math.max(1, ((n - 1) * GX + 4.7) / wide);
    // A narrow, high picture looks further down, so the lanes fill its height,
    // but never so far that their far end leaves it at the top.
    var deg = Math.PI / 180, d = 29.2 * far, tip = (26 + Math.min(1, Math.max(0, (1.6 - as) / .8)) * 20) * deg, x = .9;
    while(tip > 26 * deg && tip - Math.atan((d * Math.sin(tip) + .5) / (d * Math.cos(tip) - 2.24 - END)) > 12 * deg) tip -= deg;
    lanes.forEach(function(l){ l.rings.forEach(function(q){ q.scale.setScalar(Math.min(1, GX / FAR)); }); });
    if(S.fog){ S.fog.near = 34 * far; S.fog.far = 80 * far; }
    C.position.set(x, .7 + d * Math.sin(tip), -2.24 + d * Math.cos(tip)); C.lookAt(x, .7, -2.24);
    lanes.forEach(function(l, i){ if(l.r) k.pose(l.r, t + i * 1.37); });
  };
  // The near end of lane i: its name stands under this place.
  o.foot = function(i){ return o.proj(cx(i), .2, 2); };
  o.farEnd = function(i){ return o.proj(cx(i), .2, END); };
  o.pick = function(x, y){ return k.pick(cv, x, y, lanes.filter(function(l){ return l.hit; }).map(function(l){ return l.hit; })); };
  k.ends();
  var end = o.dispose;
  o.dispose = function(){ [wallMat, crestMat, minuteMat, emptyMat, emptyEdge].forEach(function(m){ m.dispose(); }); end(); };
  return o;
};

/* Crew: one glass box per project, a robot per session, small robots for its
   helpers. set(boxes) takes [{robots:[{st, h:[st]}]}]. at(i) is the place above
   robot i, counted over all boxes; boxAt(b) is the front edge of box b. With no
   box, three stand there with their desks and nobody at them. under is the room
   the page needs below a box for its names. */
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
      g.name = 'box';
      if(box.desks) for(var d = 0; d < box.desks; d++){ var spare = mesh(geo.desk, M.top, (d - (box.desks - 1) / 2) * SLOT, .95, .05); spare.name = 'desk'; g.add(spare); }
      var walls = mesh(sh.walls, M.glass, 0, .4 + H / 2, 0), edges = new T.LineSegments(sh.edges, need ? k.stateMats('need').line : M.edge);
      walls.renderOrder = 2; edges.position.y = .4 + H / 2;
      g.add(mesh(sh.floor, M.body), walls, edges);
      box.robots.forEach(function(s, j){
        var x = (j - (box.robots.length - 1) / 2) * SLOT, m = k.stateMats(s.st), r = k.robot(s.st), idx = places.length;
        r.b.position.set(x, .4, -.95); r.b.scale.setScalar(1.15);
        var sc = mesh(geo.screen, m.screen, x, 1.34, .1); sc.rotation.x = -.12;
        var desk = mesh(geo.desk, M.top, x, .95, .05); desk.name = 'desk';
        g.add(r.b, desk, sc);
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
  // The room above a robot, for its state and the buttons over the picture.
  var head = 28;
  o.over = 0;
  // Up to this many robots carry their title under their box.
  o.named = 8;
  o.under = 36;
  o.set = function(list){
    if(!list.length) list = [{robots: [], desks: 2}, {robots: [], desks: 2}, {robots: [], desks: 2}];
    data = list;
    // 2 to 7 columns: the number that lets the camera come closest.
    var as = o.pane.w > 1 ? o.pane.w / o.pane.h : (cv.clientWidth || 800) / (cv.clientHeight || 500), most = 2;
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
      if(!outside(4, head + o.over, o.under)) break;
      far *= 1.05;
    }
    if(S.fog){ S.fog.near = far * .9; S.fog.far = far * 2.2; }
  }
  // True when each row's box names end above the robot names of the row in front.
  function clear(){
    var low = {}, high = {};
    fronts.forEach(function(f, i){ var r = Math.floor(i / cols); low[r] = Math.max(low[r] || 0, o.proj(f.x, .2, f.z)[1] + o.under - 8); });
    places.forEach(function(p){ var r = p.r, y = o.proj(p.x, 3.3, p.z)[1] - head; if(high[r] === undefined || y < high[r]) high[r] = y; });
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
    var key = sig + o.pane.w + 'x' + o.pane.h + ' ' + o.under + ' ' + o.over;
    if(key !== solved){ solved = key; solve(); }
    else aim(Math.ceil(data.length / cols) || 1);
    // Crowded boxes give way to the flat crew; the floor stays.
    root.visible = !o.crowded;
    robots.forEach(function(r, i){ k.pose(r, t + i * 1.37); });
  };
  // How many box corners and name places are nearer to an edge than the room given.
  function outside(side, top, bottom){
    var w = o.pane.w > 1 ? o.pane.w : cv.clientWidth || 1, h = o.pane.h > 1 ? o.pane.h : cv.clientHeight || 1, count = 0;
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
