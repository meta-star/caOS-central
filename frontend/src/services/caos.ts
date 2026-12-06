// Wails bindings service: 前端透過此層直接呼叫 Go 後端（internal/app），
// 不再經過 HTTP /api。
import { App } from "../../bindings/github.com/meta-star/caOS-central/internal/app";

export interface DeviceData {
  features?: string;
  state?: { message?: string };
  [key: string]: unknown;
}

export async function getState(): Promise<Record<string, any>> {
  return (await App.GetState()) ?? {};
}

export async function getWeather(): Promise<{ online: unknown; offline: { humidity: number; temperature: number } }> {
  const w = await App.GetWeather();
  return (w ?? {}) as { online: unknown; offline: { humidity: number; temperature: number } };
}

export async function listDevices(): Promise<DeviceData[]> {
  const raw = await App.ListDevices();
  return JSON.parse(String(raw)) as DeviceData[];
}

export async function pairDevice(machineID: string, assignCode: string): Promise<unknown> {
  const raw = await App.PairDevice(machineID, assignCode);
  return JSON.parse(String(raw));
}

export async function getDevice(deviceID: string): Promise<DeviceData> {
  const raw = await App.GetDevice(deviceID);
  return JSON.parse(String(raw)) as DeviceData;
}

export async function setDeviceState(deviceID: string, state: boolean): Promise<unknown> {
  const raw = await App.SetDeviceState(deviceID, state);
  return JSON.parse(String(raw));
}

export async function deleteDevice(deviceID: string): Promise<unknown> {
  const raw = await App.DeleteDevice(deviceID);
  return JSON.parse(String(raw));
}
