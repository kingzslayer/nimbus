export type ShaderSources = {
  vertex: string;
  fragment: string;
};

const SHADER_URLS = {
  vertex: "/shaders/sky.vert.glsl",
  fragment: "/shaders/sky.frag.glsl",
} as const;

let cache: Promise<ShaderSources | null> | null = null;

async function fetchSource(url: string): Promise<string> {
  const response = await fetch(url);
  if (!response.ok) throw new Error(`${url} -> ${response.status}`);

  const text = await response.text();
  if (!text.startsWith("#version 300 es")) {
    throw new Error(`${url} did not return GLSL source`);
  }

  return text;
}

export function loadShaderSources(): Promise<ShaderSources | null> {
  if (cache) return cache;

  cache = Promise.all([fetchSource(SHADER_URLS.vertex), fetchSource(SHADER_URLS.fragment)])
    .then(([vertex, fragment]) => ({ vertex, fragment }))
    .catch((error) => {
      if (process.env.NODE_ENV !== "production") {
        console.error("[sky] failed to load shader sources", error);
      }
      cache = null;
      return null;
    });

  return cache;
}
