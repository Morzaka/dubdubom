// The staircase on the home page: it is built while the visitor scrolls, turns
// when dragged and changes its wood tone. Plain WebGL 2, no libraries. Without
// WebGL 2 the section stays an ordinary list.
{
const section = document.querySelector('.build');
const canvas = section.querySelector('canvas');
const gl = canvas.getContext('webgl2', {antialias: true});
if (gl) start();

function start() {
section.classList.add('live');

// --- Model, in metres. The corner of the room is at 0,0,0. ---

const RISE = .185, RUN = .27, WALL = 0, FLOOR = 1, WOOD = 2, PAINT = 3;
const faces = [], edges = [];

// block adds a solid over the quad q of [x, z] points. lo and hi are the
// heights at its corners, dir is the direction of the grain, upright if absent.
function block(q, lo, hi, dir, kind, order) {
	const along = dir ? norm(dir) : [0, 1, 0], side = dir ? norm([-dir[2], 0, dir[0]]) : [1, 0, 0], up = cross(side, along);
	const at = v => Array.isArray(v) ? v : [v, v, v, v];
	const p = [...q.map(([x, z], i) => [x, at(lo)[i], z]), ...q.map(([x, z], i) => [x, at(hi)[i], z])];
	const mid = [0, 1, 2].map(k => p.reduce((s, v) => s + v[k], 0) / 8);
	const seed = Math.random();
	const push = (to, v, n) => {
		to.push(...v, ...n, ...mid, dot(v, along), dot(v, side), dot(v, up), kind, order, seed);
	};
	for (const f of [[0, 1, 2, 3], [4, 5, 6, 7], [0, 1, 5, 4], [1, 2, 6, 5], [2, 3, 7, 6], [3, 0, 4, 7]]) {
		const [a, b, c, d] = f.map(i => p[i]);
		// The diagonals give a normal even when two corners coincide.
		let n = norm(cross(sub(c, a), sub(d, b)));
		if (dot(n, sub(a.map((v, i) => (v + b[i] + c[i] + d[i]) / 4), mid)) < 0) n = n.map(v => -v);
		for (const v of [a, b, c, a, c, d]) push(faces, v, n);
	}
	if (order >= 0) for (const [a, b] of [[0, 1], [1, 2], [2, 3], [3, 0], [4, 5], [5, 6], [6, 7], [7, 4], [0, 4], [1, 5], [2, 6], [3, 7]]) {
		push(edges, p[a], [0, 1, 0]);
		push(edges, p[b], [0, 1, 0]);
	}
}
const rect = (x0, x1, z0, z1) => [[x0, z0], [x1, z0], [x1, z1], [x0, z1]];
const post = (x, z, w, y0, y1, kind, order) => block(rect(x - w / 2, x + w / 2, z - w / 2, z + w / 2), y0, y1, null, kind, order);

const startZ = 1 + 4 * RUN, endX = 1 + 6 * RUN, top = 14 * RISE;
block(rect(0, 14, 0, 14), -.1, 0, [1, 0, 0], FLOOR, -1);
block(rect(-.1, 0, 0, 14), 0, 9, [0, 0, 1], WALL, -1);
block(rect(0, 14, -.1, 0), 0, 9, [1, 0, 0], WALL, -1);
block(rect(endX, 14, 0, 1), 0, top - .04, [1, 0, 0], WALL, -1);

// step adds a tread and its riser. a-b is the front edge, n points to the visitor.
function step(i, a, b, c, d, n) {
	const shift = (p, k) => [p[0] + n[0] * k, p[1] + n[1] * k];
	const y = (i + 1) * RISE, dir = [b[0] - a[0], 0, b[1] - a[1]], order = .12 + i * .04;
	block([a, b, shift(b, -.02), shift(a, -.02)], i * RISE, y - .04, dir, PAINT, order);
	block([shift(a, .035), shift(b, .035), c, d], y - .04, y, dir, WOOD, order + .02);
}
const w = 1 - Math.tan(Math.PI / 6); // where the turning steps meet the walls
for (let i = 0; i < 4; i++) {
	const z = startZ - i * RUN;
	step(i, [1, z], [0, z], [0, z - RUN], [1, z - RUN], [0, 1]);
}
step(4, [1, 1], [0, 1], [0, w], [1, 1], [0, 1]);
step(5, [1, 1], [0, w], [0, 0], [w, 0], [-.5, .866]);
step(6, [1, 1], [w, 0], [1, 0], [1, 1], [-.866, .5]);
for (let i = 0; i < 6; i++) {
	const x = 1 + i * RUN;
	step(7 + i, [x, 1], [x, 0], [x + RUN, 0], [x + RUN, 1], [-1, 0]);
}
step(13, [endX, 1], [endX, 0], [endX + 3, 0], [endX + 3, 1], [-1, 0]);

// Sloped parts: strings along both flights, then the railing.
const lower = z => RISE * (1 + (startZ - z) / RUN), upper = x => RISE * (8 + (x - 1) / RUN);
function slope(q, ys, lo, hi, order) {
	const long = q[1][0] - q[0][0] > q[3][1] - q[0][1] ? 1 : 3; // the corner at the far end
	const dir = [q[long][0] - q[0][0], ys[long] - ys[0], q[long][1] - q[0][1]];
	block(q, ys.map(y => y + lo), ys.map(y => y + hi), dir, WOOD, order);
}
function flights(half, lo, hi, order) {
	const a = lower(startZ), b = lower(1), c = upper(1), d = upper(endX);
	slope(rect(1 - half, 1 + half, 1, startZ), [b, b, a, a], lo, hi, order);
	slope(rect(1, endX, 1 - half, 1 + half), [c, d, d, c], lo, hi, order + .04);
}
flights(.022, -.3, .05, .02);
const corner = 6.5 * RISE;
slope(rect(0, .02, 1, startZ), [lower(1), lower(1), RISE, RISE], -.2, .08, .02);
slope(rect(0, .02, 0, 1), [corner, corner, 5 * RISE, 5 * RISE], -.2, .08, .04);
slope(rect(0, 1, 0, .02), [corner, 8 * RISE, 8 * RISE, corner], -.2, .08, .06);
slope(rect(1, endX, 0, .02), [upper(1), upper(endX), upper(endX), upper(1)], -.2, .08, .08);

for (const [z, x, y0, y1] of [[startZ + .02, 1, 0, 1.2], [1, 1, 0, upper(1) + 1], [1, endX + .03, top - .3, top + 1.05]]) {
	post(x, z, .1, y0, y1, PAINT, .68);
	post(x, z, .14, y1, y1 + .03, WOOD, .7);
	post(x, z, .09, y1 + .03, y1 + .06, WOOD, .7);
}
for (let i = 0; i < 8; i++) {
	const z = startZ - (i + .6) * RUN / 2;
	post(1, z, .03, lower(z) + .04, lower(z) + .84, PAINT, .72 + i * .008);
}
for (let i = 0; i < 12; i++) {
	const x = 1 + (i + .6) * RUN / 2;
	post(x, 1, .03, upper(x) + .04, upper(x) + .84, PAINT, .78 + i * .008);
}
for (let i = 1; i < 20; i++) post(endX + .03 + i * .135, 1, .03, top, top + .92, PAINT, .86 + i * .002);
flights(.033, .83, .885, .92);
block(rect(endX, endX + 3, .967, 1.033), top + .9, top + .955, [1, 0, 0], WOOD, 1);

// --- Shaders ---

const vertex = `#version 300 es
layout(location=0) in vec3 pos; layout(location=1) in vec3 normal; layout(location=2) in vec3 mid;
layout(location=3) in vec3 grain; layout(location=4) in vec3 info;
uniform mat4 view, sun; uniform float built, drawn; uniform bool lines;
out vec3 p, n, g, s; flat out vec2 kind; out float order, ink;
void main(){
	float o = info.y, t = o < 0. ? 1. : clamp((built * 1.16 - o) / .16, 0., 1.);
	float ease = 1. - pow(1. - t, 3.);
	p = pos;
	if (!lines) { p = mix(mid, pos, smoothstep(0., .5, t)); p.y += (1. - ease) * .9; }
	ink = smoothstep(o, o + .15, drawn * 1.15) * (1. - t);
	n = normal; g = grain; kind = info.xz; order = o;
	s = (sun * vec4(p, 1)).xyz * .5 + .5;
	gl_Position = view * vec4(p, 1);
}`;
const fragment = `#version 300 es
precision highp float; precision highp sampler2DShadow;
in vec3 p, n, g, s; flat in vec2 kind; in float order, ink;
uniform sampler2DShadow shade; uniform vec3 eye, light, was, tone; uniform float wave, white; uniform bool lines;
out vec4 color;
float hash(vec2 v){ v = fract(v * vec2(123.34, 456.21)); v += dot(v, v + 45.32); return fract(v.x * v.y); }
float noise(vec2 v){ vec2 i = floor(v), f = fract(v); f *= f * (3. - 2. * f);
	return mix(mix(hash(i), hash(i + vec2(1,0)), f.x), mix(hash(i + vec2(0,1)), hash(i + 1.), f.x), f.y); }
vec3 wood(vec3 base){
	float across = abs(n.y) > .5 ? g.y : g.z + g.y;
	float board = floor(across / .11 + kind.y * 7.);
	vec2 v = vec2(g.x + board * 3.7 + kind.y * 11., across);
	float bend = noise(v * vec2(1.3, 9.)) * .05;
	float rings = .5 + .5 * sin((v.y + bend) * 170. + noise(v * vec2(2., 30.)) * 5.);
	float pores = noise(v * vec2(14., 700.));
	float k = .8 + .22 * hash(vec2(board, kind.y)) + .2 * rings - .34 * smoothstep(.55, 1., pores);
	k = mix(.93, k, exp(-length(eye - p) * length(fwidth(v)) * 2.5));
	return base * k * mix(vec3(1), vec3(1.05, .97, .86), rings);
}
void main(){
	if (lines) { color = vec4(.09, .2, .55, 1) * ink * .8; return; }
	vec3 N = normalize(n), V = normalize(eye - p), H = normalize(light + V);
	vec3 c; float gloss = 0., ao = 1.;
	if (kind.x < .5) {
		c = vec3(.84, .74, .58) * (.96 + .07 * noise(p.xy * 5. + p.zz * 5.) );
		ao = mix(.62, 1., smoothstep(0., .5, p.y));
		ao *= mix(.7, 1., smoothstep(0., .6, N.x > .5 ? p.z : p.x));
	} else if (kind.x < 1.5) {
		vec2 tile = abs(fract(p.xz / .6) - .5);
		c = vec3(.50, .44, .37) * (.94 + .1 * hash(floor(p.xz / .6))) * mix(.72, 1., smoothstep(.5, .494, max(tile.x, tile.y)));
		ao = mix(.55, 1., smoothstep(0., .6, p.x)) * mix(.55, 1., smoothstep(0., .6, p.z)); gloss = .25;
	} else {
		c = wood(mix(was, tone, smoothstep(order, order + .2, wave * 1.2))); gloss = .5;
		if (kind.x > 2.5) { c = mix(c, vec3(.86, .83, .77), white); gloss = mix(gloss, .2, white); }
	}
	float lit = 0.;
	for (int i = 0; i < 12; i++) {
		float a = float(i) * 2.4, r = sqrt(float(i) + .5) * .0009;
		lit += texture(shade, vec3(s.xy + vec2(cos(a), sin(a)) * r, s.z - .0016));
	}
	vec2 pane = abs(fract(s.xy * vec2(4.6, 3.4) + vec2(.12, .1)) - .5);
	float window = smoothstep(.47, .40, pane.x) * smoothstep(.47, .41, pane.y);
	window *= smoothstep(.04, .1, s.x) * smoothstep(.98, .92, s.x) * smoothstep(.02, .08, s.y) * smoothstep(.98, .92, s.y);
	lit *= max(dot(N, light), 0.) / 12. * mix(.3, 1., window);
	vec3 sky = mix(vec3(.36, .29, .23), vec3(.56, .54, .53), N.y * .5 + .5) * ao;
	vec3 o = c * (sky + lit * vec3(2.1, 1.75, 1.3));
	float edge = pow(1. - max(dot(N, V), 0.), 4.);
	o += gloss * (lit * pow(max(dot(N, H), 0.), 70.) * .9 + edge * .22);
	color = vec4(pow(1. - exp(-o * 1.35), vec3(1. / 2.2)), 1);
}`;
const program = gl.createProgram();
for (const [type, source] of [[gl.VERTEX_SHADER, vertex], [gl.FRAGMENT_SHADER, fragment]]) {
	const shader = gl.createShader(type);
	gl.shaderSource(shader, source);
	gl.compileShader(shader);
	gl.attachShader(program, shader);
}
gl.linkProgram(program);
gl.useProgram(program);
const u = name => gl.getUniformLocation(program, name);
const U = Object.fromEntries(['view', 'sun', 'built', 'drawn', 'lines', 'eye', 'light', 'was', 'tone', 'wave', 'white'].map(k => [k, u(k)]));

function buffer(data) {
	const array = gl.createVertexArray();
	gl.bindVertexArray(array);
	gl.bindBuffer(gl.ARRAY_BUFFER, gl.createBuffer());
	gl.bufferData(gl.ARRAY_BUFFER, new Float32Array(data), gl.STATIC_DRAW);
	for (let i = 0; i < 5; i++) {
		gl.enableVertexAttribArray(i);
		gl.vertexAttribPointer(i, 3, gl.FLOAT, false, 60, i * 12);
	}
	return array;
}
const solid = buffer(faces), wire = buffer(edges);

const SHADOW = 2048;
const shade = gl.createTexture();
gl.bindTexture(gl.TEXTURE_2D, shade);
gl.texStorage2D(gl.TEXTURE_2D, 1, gl.DEPTH_COMPONENT24, SHADOW, SHADOW);
gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_COMPARE_MODE, gl.COMPARE_REF_TO_TEXTURE);
gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.LINEAR);
gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.LINEAR);
gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE);
gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE);
const depth = gl.createFramebuffer();
gl.bindFramebuffer(gl.FRAMEBUFFER, depth);
gl.framebufferTexture2D(gl.FRAMEBUFFER, gl.DEPTH_ATTACHMENT, gl.TEXTURE_2D, shade, 0);
gl.enable(gl.DEPTH_TEST);
gl.blendFunc(gl.ONE, gl.ONE_MINUS_SRC_ALPHA);

// --- State. Each value glides to its target. ---

const calm = matchMedia('(prefers-reduced-motion: reduce)').matches;
const form = section.querySelector('form'), list = section.querySelector('ol');
const linear = hex => [1, 3, 5].map(i => (parseInt(hex.slice(i, i + 2), 16) / 255) ** 2.2);
const chosen = () => linear(form.tone.value);
const now = {built: 0, drawn: 0, turn: 0, tilt: 0, white: form.white.checked ? 1 : 0, wave: 1};
const goal = {...now};
let was = chosen(), tone = was, visible = false, frame = 0, last = 0;

function scrolled() {
	const clamp = v => Math.min(1, Math.max(0, v)), h = innerHeight;
	const r = list.getBoundingClientRect();
	const way = clamp((h * .8 - r.top) / (r.height - list.lastElementChild.offsetHeight * .6));
	goal.drawn = calm ? 1 : clamp((h - canvas.getBoundingClientRect().top) / (h * .9));
	goal.built = calm ? 1 : clamp((way - .22) / .78);
	wake();
}
function wake() {
	if (visible && !frame) { last = performance.now(); frame = requestAnimationFrame(draw); }
}

function draw(time) {
	frame = 0;
	const step = Math.min(.05, Math.max(0, (time - last) / 1000));
	last = time;
	let moving = false;
	for (const k in goal) {
		const d = goal[k] - now[k];
		if (calm || Math.abs(d) < .0005) now[k] = goal[k];
		else { now[k] += k === 'wave' ? Math.min(d, step * .9) : d * (1 - Math.exp(-step * 7)); moving = true; }
	}

	const ratio = Math.min(devicePixelRatio, 2);
	const W = Math.round(canvas.clientWidth * ratio), H = Math.round(canvas.clientHeight * ratio);
	if (canvas.width !== W || canvas.height !== H) { canvas.width = W; canvas.height = H; }

	const light = norm([.62, .95, .8]);
	const sun = mul(ortho(3.6, 12), look(add([1.7, 1.3, .9], light.map(v => v * 6)), [1.7, 1.3, .9]));
	const target = [1.5, 1.6, .9], angle = .62 - now.built * .12 + now.turn, tilt = .3 + now.tilt;
	const far = Math.max(8.4, 8 * H / W);
	const eye = add(target, [Math.sin(angle) * Math.cos(tilt) * far, Math.sin(tilt) * far, Math.cos(angle) * Math.cos(tilt) * far]);
	const view = mul(perspective(.5, W / H), look(eye, target));

	for (const k of ['built', 'drawn', 'wave', 'white']) gl.uniform1f(U[k], now[k]);
	gl.uniformMatrix4fv(U.sun, false, sun);
	gl.uniform3fv(U.eye, eye);
	gl.uniform3fv(U.light, light);
	gl.uniform3fv(U.was, was);
	gl.uniform3fv(U.tone, tone);
	gl.uniform1i(U.lines, 0);
	gl.bindVertexArray(solid);

	const count = faces.length / 15;
	gl.bindTexture(gl.TEXTURE_2D, null); // not read while it is written
	gl.bindFramebuffer(gl.FRAMEBUFFER, depth);
	gl.viewport(0, 0, SHADOW, SHADOW);
	gl.clear(gl.DEPTH_BUFFER_BIT);
	gl.uniformMatrix4fv(U.view, false, sun);
	gl.drawArrays(gl.TRIANGLES, 0, count);

	gl.bindFramebuffer(gl.FRAMEBUFFER, null);
	gl.bindTexture(gl.TEXTURE_2D, shade);
	gl.viewport(0, 0, W, H);
	gl.clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT);
	gl.uniformMatrix4fv(U.view, false, view);
	gl.drawArrays(gl.TRIANGLES, 0, count);
	gl.enable(gl.BLEND);
	gl.uniform1i(U.lines, 1);
	gl.bindVertexArray(wire);
	gl.drawArrays(gl.LINES, 0, edges.length / 15);
	gl.disable(gl.BLEND);
	if (moving) wake();
}

// --- Visitor ---

form.addEventListener('change', e => {
	if (e.target.name === 'tone') { was = tone; tone = chosen(); now.wave = 0; goal.wave = 1; }
	goal.white = form.white.checked ? 1 : 0;
	wake();
});
form.addEventListener('submit', e => e.preventDefault());
let grip; // the last position while dragging
canvas.addEventListener('pointerdown', e => { canvas.setPointerCapture(e.pointerId); grip = e; });
canvas.addEventListener('pointermove', e => {
	if (!canvas.hasPointerCapture(e.pointerId)) return;
	goal.turn = Math.min(.45, Math.max(-.6, goal.turn - (e.clientX - grip.clientX) * .005));
	if (e.pointerType === 'mouse') goal.tilt = Math.min(.5, Math.max(-.22, goal.tilt + (e.clientY - grip.clientY) * .004));
	grip = e;
	wake();
});
canvas.addEventListener('keydown', e => {
	const d = {ArrowLeft: .12, ArrowRight: -.12}[e.key];
	if (d) { goal.turn = Math.min(.45, Math.max(-.6, goal.turn + d)); wake(); }
});
addEventListener('scroll', scrolled, {passive: true});
new ResizeObserver(scrolled).observe(canvas);
new IntersectionObserver(([e]) => { visible = e.isIntersecting; scrolled(); }).observe(canvas);
}

// --- Vectors and column-major matrices ---

function sub(a, b) { return a.map((v, i) => v - b[i]); }
function add(a, b) { return a.map((v, i) => v + b[i]); }
function dot(a, b) { return a.reduce((s, v, i) => s + v * b[i], 0); }
function norm(a) { const l = Math.hypot(...a) || 1; return a.map(v => v / l); }
function cross(a, b) { return [a[1] * b[2] - a[2] * b[1], a[2] * b[0] - a[0] * b[2], a[0] * b[1] - a[1] * b[0]]; }
function mul(a, b) { return a.map((_, i) => [0, 1, 2, 3].reduce((s, k) => s + a[k * 4 + i % 4] * b[(i >> 2) * 4 + k], 0)); }
function look(eye, target) {
	const z = norm(sub(eye, target)), x = norm(cross([0, 1, 0], z)), y = cross(z, x);
	return [x[0], y[0], z[0], 0, x[1], y[1], z[1], 0, x[2], y[2], z[2], 0, -dot(x, eye), -dot(y, eye), -dot(z, eye), 1];
}
function perspective(fov, aspect) {
	const f = 1 / Math.tan(fov / 2), near = 1, far = 40;
	return [f / aspect, 0, 0, 0, 0, f, 0, 0, 0, 0, (far + near) / (near - far), -1, 0, 0, 2 * far * near / (near - far), 0];
}
function ortho(size, far) { return [1 / size, 0, 0, 0, 0, 1 / size, 0, 0, 0, 0, -2 / far, 0, 0, 0, -1, 1]; }
}
