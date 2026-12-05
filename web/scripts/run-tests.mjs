import { build } from 'esbuild';
import { mkdirSync, mkdtempSync, rmSync } from 'node:fs';
import path from 'node:path';
import { spawnSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';

const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);
const webRoot = path.resolve(__dirname, '..');

const testEntries = [
  path.join(webRoot, 'src/utils/offlineCache.test.ts'),
  path.join(webRoot, 'src/utils/markdown.test.ts'),
  path.join(webRoot, 'src/utils/calendarLayout.test.ts'),
  path.join(webRoot, 'src/stores/notes.test.ts'),
  path.join(webRoot, 'src/stores/calendar.test.ts'),
  path.join(webRoot, 'src/stores/ui.test.ts'),
  path.join(webRoot, 'src/views/refactorContract.test.ts'),
];

const stubVueAndRouterPlugin = {
  name: 'stub-vue-and-router',
  setup(pluginBuild) {
    pluginBuild.onResolve({ filter: /(\/router$|\.vue$)/ }, (args) => ({
      path: args.path,
      namespace: 'test-stub',
    }));
    pluginBuild.onLoad({ filter: /.*/, namespace: 'test-stub' }, () => ({
      contents: `
        export default {
          currentRoute: { value: { path: '/', fullPath: '/' } },
          replace: async () => {},
          push: async () => {},
        };
      `,
      loader: 'js',
    }));
  },
};

const cacheParent = path.join(webRoot, 'node_modules', '.cache');
mkdirSync(cacheParent, { recursive: true });
const tempOutDir = mkdtempSync(path.join(cacheParent, 'chronolog-tests-'));

try {
  const outFiles = [];
  for (const entry of testEntries) {
    const baseName = path.basename(entry, '.ts') + '.mjs';
    const outfile = path.join(tempOutDir, baseName);
    await build({
      entryPoints: [entry],
      outfile,
      bundle: true,
      platform: 'node',
      format: 'esm',
      target: 'node22',
      external: ['node:*', 'pinia', 'axios', '@capacitor/core'],
      plugins: [stubVueAndRouterPlugin],
      logLevel: 'silent',
    });
    outFiles.push(outfile);
  }

  const res = spawnSync(process.execPath, ['--test', ...outFiles], {
    cwd: webRoot,
    stdio: 'inherit',
  });
  if (res.status !== 0) {
    process.exitCode = res.status ?? 1;
  }
} finally {
  rmSync(tempOutDir, { recursive: true, force: true });
}
