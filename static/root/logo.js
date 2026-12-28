// The living logo: the oak leaf sways, light runs along its veins and "dub" is
// lit like carved wood. It redraws logo.svg with WebGL 2, no libraries. Without
// WebGL 2, or when the visitor asks for less motion, the picture stays still.
{
const link = document.querySelector('.logo'), WIDTH = 905, HEIGHT = 230;
if (!matchMedia('(prefers-reduced-motion: reduce)').matches) {
	fetch('/logo.svg').then(r => r.text()).then(start);
}

const vertex = `#version 300 es
in vec2 at; uniform float time, wind; uniform vec2 push; uniform bool leaf;
out vec2 p; out vec3 n;
float bend(vec2 v){
	float x = max(0., v.x - 180.) / 700., y = (v.y - 185.) / 185.;
	return wind * (sin(time * 2.1 - x * 3.4) * 16. * x + sin(time * 3.3 - x * 7. + y * 2.) * 5. * x * (.4 + abs(y)))
		+ push.y * 26. * x * x + push.x * 20. * x * y;
}
void main(){
	p = at; n = vec3(0, 0, 1);
	vec2 q = at;
	if (leaf) {
		float z = bend(at);
		n = normalize(vec3(z - bend(at + vec2(4, 0)), z - bend(at + vec2(0, 4)), 4.));
		q += vec2(-abs(z) * .12, z * .55) + (at - vec2(180, 185)) * z * .0009;
	}
	gl_Position = vec4(q.x / 452.5 - 1., 1. - q.y / 115., 0, 1);
}`;
const fragment = `#version 300 es
precision highp float;
in vec2 p; in vec3 n; uniform sampler2D shape, wooden; uniform bool leaf; uniform vec2 lamp; uniform float time, sap;
out vec4 color;
float hash(vec2 v){ v = fract(v * vec2(123.34, 456.21)); v += dot(v, v + 45.32); return fract(v.x * v.y); }
float noise(vec2 v){ vec2 i = floor(v), f = fract(v); f *= f * (3. - 2. * f);
	return mix(mix(hash(i), hash(i + vec2(1,0)), f.x), mix(hash(i + vec2(0,1)), hash(i + 1.), f.x), f.y); }
float cells(vec2 v){ vec2 i = floor(v), f = fract(v); float a = 9., b = 9.;
	for (int y = -1; y < 2; y++) for (int x = -1; x < 2; x++) {
		vec2 o = vec2(x, y); float d = length(o + .15 + .7 * vec2(hash(i + o), hash(i + o + 7.)) - f);
		if (d < a) { b = a; a = d; } else b = min(b, d);
	}
	return smoothstep(.16, .0, b - a); }
vec2 uv(vec2 v){ return vec2(v.x / 905., (v.y + 40.) / 360.); }
float height(vec2 v){ // carved letters: a raised rim around a sunken inlay
	float d = texture(wooden, uv(v)).r * 17.5;
	return smoothstep(0., 3., d) * 3. - smoothstep(4., 6.5, d) * 2.2 + smoothstep(7., 15., d) * 1.2; }
void main(){
	vec3 L = normalize(vec3(lamp - p, 170.));
	if (leaf) {
		vec3 t = texture(shape, uv(p)).rgb;
		float glow = smoothstep(0., .5, t.b), letter = smoothstep(.5, .53, t.b);
		vec3 N = normalize(n + vec3(noise(p * .03) - .5, noise(p * .03 + 9.) - .5, 0) * .35 + vec3(t.g * .25));
		vec3 c = mix(vec3(.56, .70, .02), vec3(.76, .83, .05), noise(p * .012 + 3.));
		c = mix(c, vec3(.93, .86, .02), glow * .55);
		c *= 1. - .13 * cells(p / 9.) - .09 * cells(p / 23.);
		c = mix(c, vec3(.30, .43, .03), t.g * .85);
		float pulse = exp(-pow((p.x - sap) / 70., 2.));
		c += vec3(.75, .8, .25) * pulse * (t.g * .9 + .12);
		c *= .62 + .55 * max(dot(N, L), 0.) + .5 * smoothstep(.0, .5, abs(n.y));
		c += vec3(1., .98, .8) * pow(max(dot(N, normalize(L + vec3(0, 0, 1))), 0.), 40.) * .22;
		c = mix(c, vec3(.36, .22, .1), smoothstep(204., 192., p.x) );
		vec2 s = uv(p - vec2(-4, 7));
		c *= 1. - .45 * smoothstep(0., .3, texture(wooden, s).r);
		c *= 1. - .3 * smoothstep(.36, .5, texture(shape, uv(p - vec2(-2, 5))).b);
		c = mix(c, vec3(1, 1, .98) * (.93 + .1 * max(dot(N, L), 0.)), letter);
		color = vec4(c, 1) * t.r;
		return;
	}
	float d = texture(wooden, uv(p)).r * 17.5, a = smoothstep(0., 1.2, d);
	float shadow = .4 * smoothstep(0., .5, texture(wooden, uv(p - vec2(-3, 5))).r);
	vec3 N = normalize(vec3(height(p - vec2(1, 0)) - height(p + vec2(1, 0)), height(p - vec2(0, 1)) - height(p + vec2(0, 1)), 1.6));
	float inlay = smoothstep(5., 6.5, d);
	vec2 block = floor(p / vec2(17, 13) + vec2(0, .5 * mod(floor(p.x / 17.), 2.)));
	float turn = hash(block + 3.);
	vec2 g = turn > .5 ? p : p.yx;
	float ring = .5 + .5 * sin(g.y * 1.9 + noise(vec2(g.x * .06, g.y * .3) + turn * 40.) * 9.);
	vec3 c = mix(vec3(.25, .11, .05), vec3(.56, .33, .17), hash(block)) * (.75 + .4 * ring);
	vec3 rim = vec3(.66, .44, .26) * (.8 + .3 * noise(p * vec2(.09, .9)));
	c = mix(rim, c, inlay) * mix(.45, 1., smoothstep(0., 2.2, d)) * (1. - .45 * smoothstep(1.6, 0., abs(d - 5.4)));
	c *= .4 + .95 * max(dot(N, L), 0.);
	c += vec3(1., .9, .72) * pow(max(dot(N, normalize(L + vec3(0, 0, 1))), 0.), 28.) * .5;
	color = vec4(pow(c, vec3(.82)) * a, a + shadow * (1. - a));
}`;

async function start(source) {
	const path = id => source.match(new RegExp(`id="${id}" d="([^"]*)"`))[1];
	const canvas = document.createElement('canvas');
	const gl = canvas.getContext('webgl2', {antialias: true, alpha: true});
	if (!gl) return;

	// The paths become height maps: strokes from wide to narrow, dark to bright.
	const ramp = (id, from, steps, color) => Array.from({length: steps}, (_, i) =>
		`<path d="${path(id)}" stroke-width="${from * (1 - i / steps)}" stroke="${color((i + 1) / steps)}"/>`).join('');
	const blue = v => `rgb(0 0 ${Math.round(v * 255)})`, red = v => `rgb(${Math.round(v * 255)} 0 0)`;
	const add = 'style="mix-blend-mode:lighten"';
	const shape = await picture(`<path d="${path('leaf')}" fill="red"/><path d="${path('rib')}" fill="#ff0" ${add}/>
		<g fill="none" stroke-linecap="round"><path d="${path('veins')}" stroke="#0f0" stroke-width="4.5" ${add}/><path d="${path('twigs')}" stroke="#0b0" stroke-width="1.8" ${add}/>
		<g stroke-linecap="butt" ${add}>${ramp('light', 72, 24, v => blue(v * .49))}<path d="${path('light')}" stroke="${blue(1)}" stroke-width="28"/></g></g>`);
	const wooden = await picture(`<g fill="none">${ramp('wood', 35, 35, red)}</g>`);

	const program = gl.createProgram();
	for (const [type, text] of [[gl.VERTEX_SHADER, vertex], [gl.FRAGMENT_SHADER, fragment]]) {
		const shader = gl.createShader(type);
		gl.shaderSource(shader, text);
		gl.compileShader(shader);
		gl.attachShader(program, shader);
	}
	gl.linkProgram(program);
	gl.useProgram(program);
	const u = name => gl.getUniformLocation(program, name);
	[shape, wooden].forEach((image, i) => {
		gl.activeTexture(gl.TEXTURE0 + i);
		gl.bindTexture(gl.TEXTURE_2D, gl.createTexture());
		gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA, gl.RGBA, gl.UNSIGNED_BYTE, image);
		gl.generateMipmap(gl.TEXTURE_2D);
		gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.LINEAR_MIPMAP_LINEAR);
		gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE);
		gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE);
	});
	gl.uniform1i(u('shape'), 0);
	gl.uniform1i(u('wooden'), 1);

	const grid = [], NX = 48, NY = 12;
	for (let y = 0; y < NY; y++) for (let x = 0; x < NX; x++) {
		for (const [i, j] of [[0, 0], [1, 0], [0, 1], [0, 1], [1, 0], [1, 1]]) grid.push((x + i) / NX * WIDTH, (y + j) / NY * 360 - 40);
	}
	gl.bindBuffer(gl.ARRAY_BUFFER, gl.createBuffer());
	gl.bufferData(gl.ARRAY_BUFFER, new Float32Array(grid), gl.STATIC_DRAW);
	const at = gl.getAttribLocation(program, 'at');
	gl.enableVertexAttribArray(at);
	gl.vertexAttribPointer(at, 2, gl.FLOAT, false, 0, 0);
	gl.enable(gl.BLEND);
	gl.blendFunc(gl.ONE, gl.ONE_MINUS_SRC_ALPHA);

	// The leaf keeps moving for a few seconds after a gust and then rests.
	const lamp = [250, 40], aim = [250, 40], push = [0, 0], speed = [0, 0];
	let wind = 1, sap = 100, last = 0, frame = 0, visible = true;
	const U = Object.fromEntries(['time', 'wind', 'push', 'lamp', 'sap', 'leaf'].map(k => [k, u(k)]));
	function wake() { if (!frame && visible) { last = performance.now(); frame = requestAnimationFrame(draw); } }
	function gust(strength) {
		wind = Math.min(1.4, wind + strength);
		if (sap > 1100) sap = 100;
		wake();
	}
	function draw(time) {
		frame = 0;
		const dt = Math.min(.04, Math.max(0, (time - last) / 1000));
		last = time;
		wind *= Math.exp(-dt * .28);
		sap += dt * 520;
		let energy = wind > .04 || sap < 1100 ? 1 : 0;
		for (let i = 0; i < 2; i++) {
			speed[i] += (-push[i] * 60 - speed[i] * 5) * dt; // a damped spring
			push[i] += speed[i] * dt;
			lamp[i] += (aim[i] - lamp[i]) * (1 - Math.exp(-dt * 6));
			energy += Math.abs(speed[i]) > .01 || Math.abs(aim[i] - lamp[i]) > .5;
		}
		const ratio = Math.min(devicePixelRatio, 2);
		const w = Math.round(canvas.clientWidth * ratio), h = Math.round(canvas.clientHeight * ratio);
		if (canvas.width !== w || canvas.height !== h) { canvas.width = w; canvas.height = h; }
		gl.viewport(0, 0, w, h);
		gl.clear(gl.COLOR_BUFFER_BIT);
		gl.uniform1f(U.time, time / 1000);
		gl.uniform1f(U.wind, wind);
		gl.uniform1f(U.sap, sap);
		gl.uniform2fv(U.push, push);
		gl.uniform2fv(U.lamp, lamp);
		for (const leaf of [1, 0]) {
			gl.uniform1i(U.leaf, leaf);
			gl.drawArrays(gl.TRIANGLES, 0, grid.length / 2);
		}
		if (energy) wake();
	}

	const move = (e, force) => {
		const r = canvas.getBoundingClientRect();
		const x = (e.clientX - r.left) / r.width * WIDTH, y = (e.clientY - r.top) / r.height * HEIGHT;
		speed[0] += Math.max(-20, Math.min(20, x - aim[0])) * force;
		speed[1] += Math.max(-20, Math.min(20, y - aim[1])) * force;
		aim[0] = x;
		aim[1] = y;
		wake();
	};
	link.addEventListener('pointerenter', () => gust(.35));
	link.addEventListener('pointermove', e => move(e, .08));
	link.addEventListener('pointerdown', e => { move(e, 0); speed[1] += 7; gust(.8); });
	document.querySelector('header').addEventListener('pointermove', e => { if (!link.contains(e.target)) move(e, 0); });
	let scroll = scrollY;
	addEventListener('scroll', () => {
		speed[1] += Math.max(-2, Math.min(2, (scroll - scrollY) * .05));
		scroll = scrollY;
		wake();
	}, {passive: true});
	new ResizeObserver(wake).observe(canvas);
	new IntersectionObserver(([e]) => { visible = e.isIntersecting; if (visible) gust(.3); }).observe(canvas);
	link.append(canvas);
	link.classList.add('alive');
	wake();
}

// picture draws SVG shapes at twice the logo's size, with room above and below.
async function picture(shapes) {
	const image = new Image(), canvas = document.createElement('canvas');
	image.src = 'data:image/svg+xml,' + encodeURIComponent(
		`<svg xmlns="http://www.w3.org/2000/svg" width="1810" height="720" viewBox="0 -40 905 360"><path d="M0-40h905v360H0z"/>${shapes}</svg>`);
	await image.decode();
	canvas.width = 1810;
	canvas.height = 720;
	canvas.getContext('2d').drawImage(image, 0, 0);
	return canvas;
}
}
