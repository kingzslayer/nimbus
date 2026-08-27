#version 300 es
precision highp float;

out vec4 fragColor;

uniform vec2 uResolution;
uniform float uTime;
uniform vec3 uStops[5];
uniform vec3 uGlow;
uniform vec3 uCloudLit;
uniform vec3 uCloudShadow;
uniform vec2 uSunUV;
uniform float uSunAltitude;
uniform float uCloudCover;
uniform float uCloudDensity;
uniform float uPrecip;
uniform float uPrecipType;
uniform float uHaze;
uniform float uStars;
uniform float uWind;
uniform float uLightning;

float hash21(vec2 p) {
  p = fract(p * vec2(123.34, 456.21));
  p += dot(p, p + 45.32);
  return fract(p.x * p.y);
}

vec2 hash22(vec2 p) {
  float n = hash21(p);
  return vec2(n, hash21(p + n * 17.13));
}

float noise(vec2 p) {
  vec2 i = floor(p);
  vec2 f = fract(p);
  vec2 u = f * f * (3.0 - 2.0 * f);
  float a = hash21(i);
  float b = hash21(i + vec2(1.0, 0.0));
  float c = hash21(i + vec2(0.0, 1.0));
  float d = hash21(i + vec2(1.0, 1.0));
  return mix(mix(a, b, u.x), mix(c, d, u.x), u.y);
}

float fbm2(vec2 p) {
  return noise(p) * 0.62 + noise(p * 2.03) * 0.31;
}

float fbm4(vec2 p) {
  float total = 0.0;
  float amp = 0.52;
  for (int i = 0; i < 4; i++) {
    total += noise(p) * amp;
    p *= 2.04;
    amp *= 0.5;
  }
  return total;
}

vec3 skyGradient(float t) {
  t = clamp(t, 0.0, 1.0) * 4.0;
  int idx = min(int(floor(t)), 3);
  float f = smoothstep(0.0, 1.0, fract(t));
  return mix(uStops[idx], uStops[idx + 1], f);
}

vec3 celestialGlow(vec2 auv, float aspect, float occlusion) {
  vec2 sunPos = vec2(uSunUV.x * aspect, uSunUV.y);
  float dist = distance(auv, sunPos);
  float above = smoothstep(-0.28, 0.18, uSunAltitude);

  float wide = exp(-dist * 2.1) * 0.5;
  float tight = exp(-dist * 8.5) * 0.65;
  vec3 halo = uGlow * (wide + tight) * mix(0.4, 1.0, above) * occlusion;

  float radius = mix(0.016, 0.026, 1.0 - above);
  float disc = smoothstep(radius, radius * 0.5, dist);

  return halo + uGlow * 1.12 * disc * occlusion * 0.92;
}

float starField(vec2 auv, float verticalFade) {
  vec2 grid = auv * 250.0;
  vec2 cell = floor(grid);
  vec2 f = fract(grid) - 0.5;
  vec2 rnd = hash22(cell);
  float present = step(0.966, rnd.x);
  float twinkle = 0.45 + 0.55 * sin(uTime * (1.4 + rnd.y * 3.2) + rnd.x * 37.0);
  float d = length(f - (rnd - 0.5) * 0.55);
  return smoothstep(0.06, 0.0, d) * present * twinkle * verticalFade;
}

float rainLayers(vec2 auv) {
  float slant = clamp(uWind * 0.011, 0.0, 0.42);
  float density = uPrecip * uPrecip;
  float speed = mix(0.5, 1.35, uPrecip);
  float threshold = mix(0.965, 0.55, density);
  float stretch = mix(0.28, 0.12, uPrecip);
  float total = 0.0;

  for (int i = 0; i < 3; i++) {
    float fi = float(i);
    float scale = 88.0 + fi * 54.0;
    vec2 ruv = vec2(auv.x + auv.y * slant, auv.y) * vec2(scale * 0.6, scale * stretch);
    ruv.y += uTime * (1.5 + fi * 0.7) * 9.0 * speed;
    vec2 cell = floor(ruv);
    vec2 f = fract(ruv);
    vec2 rnd = hash22(cell);
    float present = step(threshold, rnd.x);
    float streak = smoothstep(0.5, 0.0, abs(f.x - rnd.y) * 11.0) * smoothstep(0.0, 0.9, f.y);
    total += streak * present * (0.34 + fi * 0.12);
  }

  return total;
}

float snowLayers(vec2 auv) {
  float total = 0.0;

  for (int i = 0; i < 3; i++) {
    float fi = float(i);
    vec2 suv = auv * (24.0 + fi * 17.0);
    suv.y += uTime * (0.32 + fi * 0.2);
    suv.x += sin(uTime * (0.4 + fi * 0.28) + suv.y * 0.55) * 0.42;
    vec2 cell = floor(suv);
    vec2 f = fract(suv) - 0.5;
    vec2 rnd = hash22(cell);
    float present = step(0.82, rnd.x);
    float d = length(f - (rnd - 0.5) * 0.5);
    total += smoothstep(0.11, 0.0, d) * present * (0.48 + fi * 0.2);
  }

  return total;
}

void main() {
  vec2 uv = gl_FragCoord.xy / uResolution;
  float aspect = uResolution.x / uResolution.y;
  vec2 auv = vec2(uv.x * aspect, uv.y);

  float occlusion = 1.0 - uCloudCover * 0.78;
  vec3 color = skyGradient(1.0 - uv.y);
  color += celestialGlow(auv, aspect, occlusion);

  if (uStars > 0.002) {
    color += vec3(0.86, 0.91, 1.0) * starField(auv, smoothstep(0.0, 0.4, uv.y)) * uStars;
  }

  float horizon = 0.14;
  float depth = max(uv.y - horizon, 0.014);
  vec2 cuv = vec2((uv.x - 0.5) * aspect / depth, 0.34 / depth);
  cuv += vec2(uTime * uWind * 0.010, uTime * uWind * 0.0032);

  float warp = fbm2(cuv * 0.55 + uTime * 0.008);
  float density = fbm4(cuv * 0.85 + warp * 0.85);

  float threshold = (1.0 - uCloudCover) * 0.88;
  float mask = smoothstep(threshold, threshold + 0.26, density);
  mask *= smoothstep(0.0, 0.11, uv.y - horizon);
  mask *= mix(0.5, 1.0, uCloudDensity);

  vec2 towardSun = normalize(vec2(uSunUV.x - 0.5, 0.32) + 0.0001);
  float densityLit = fbm4((cuv + towardSun * 0.32) * 0.85 + warp * 0.85);
  float shade = clamp((density - densityLit) * 2.6 + 0.5, 0.0, 1.0);
  color = mix(color, mix(uCloudShadow, uCloudLit, shade), mask * 0.9);

  color += vec3(1.0, 0.98, 0.93) * uLightning * (0.22 + mask * 0.78);

  if (uPrecip > 0.002) {
    if (uPrecipType < 1.5) {
      color += vec3(0.78, 0.85, 0.95) * rainLayers(auv) * (0.1 + uPrecip * 0.8);
    } else {
      color += vec3(1.0) * snowLayers(auv) * (0.28 + uPrecip * 0.62);
    }
  }

  vec3 hazeColor = mix(uStops[4], vec3(1.0), 0.32);
  color = mix(color, hazeColor, uHaze * smoothstep(0.78, 0.0, uv.y) * 0.72);

  float vignette = smoothstep(1.3, 0.32, length((uv - 0.5) * vec2(aspect, 1.0)));
  color *= mix(0.85, 1.0, vignette);

  color += (hash21(gl_FragCoord.xy + fract(uTime) * 91.7) - 0.5) * 0.013;

  fragColor = vec4(color, 1.0);
}
