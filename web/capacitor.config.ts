import type { CapacitorConfig } from '@capacitor/cli';

const config: CapacitorConfig = {
  appId: 'space.uufang.chronolog',
  appName: 'ChronoLog',
  webDir: 'dist',
  server: {
    androidScheme: 'https',
  },
};

export default config;
