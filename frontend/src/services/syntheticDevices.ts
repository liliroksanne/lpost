export type DevicePlatform = 'mixed' | 'android' | 'ios' | 'pc';
const platforms = ['android', 'ios', 'pc'] as const;
const devices = {
  android: { prefix: 'SIMAND', model: 'Android QA', platform: 'Android' },
  ios: { prefix: 'SIMIOS', model: 'iPhone QA', platform: 'iOS' },
  pc: { prefix: 'SIMPC', model: 'PC QA', platform: 'PC' },
};

export function syntheticDevice(platform: DevicePlatform, index = 0) {
  const device = devices[platform === 'mixed' ? platforms[index % platforms.length] : platform];
  const serial = (device.prefix + crypto.randomUUID().replaceAll('-', '').toUpperCase()).slice(0, 18);
  return { serial, devicePlatform: device.platform, deviceModel: device.model };
}

export function validDeviceVariable(name: string): boolean {
  return /^[A-Za-z_][A-Za-z0-9_.-]*$/.test(name) &&
    !['status', 'laststatus', 'lasterror', 'baseurl', '__proto__'].includes(name.toLowerCase());
}

export function validDeviceBodyPath(path: string): boolean {
  return path.split('.').every((key) => /^[A-Za-z0-9_-]+$/.test(key) && key !== '__proto__');
}
