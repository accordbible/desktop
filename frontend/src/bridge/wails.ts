// Typed bridge to Wails v3 Go backend methods and runtime events
import { Events, Window as WailsWindow } from '@wailsio/runtime'
import * as AppBindings from '../../bindings/github.com/accordbible/desktop/app'

declare global {
  interface Window {
    emitEvent?: (name: string, args: any[]) => void
  }
}

const appMethods = AppBindings as unknown as Record<string, (...args: any[]) => Promise<any>>

export async function callGo<T = any>(method: string, ...args: any[]): Promise<T> {
  const fn = appMethods[method]
  if (typeof fn !== 'function') {
    throw new Error(`Wails Go method "${method}" is not available`)
  }
  return await fn(...args)
}

export function onGoEvent(eventName: string, cb: (...data: any[]) => void): () => void {
  return Events.On(eventName, (ev: any) => {
    if (ev && typeof ev === 'object' && 'data' in ev) {
      cb(ev.data)
    } else {
      cb(ev)
    }
  })
}

export function setWindowTitle(title: string): void {
  try {
    void WailsWindow.SetTitle(title)
  } catch {
    // ignore outside Wails runtime
  }
}
