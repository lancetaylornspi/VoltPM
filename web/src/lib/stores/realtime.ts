/**
 * Real-time WebSocket store.
 * Connects to the realtime-svc and dispatches events to subscribers.
 */
import { writable, derived } from 'svelte/store';

type EventHandler = (event: RealtimeEvent) => void;

export interface RealtimeEvent {
  type: string;
  entity_type?: string;
  entity_id?: string;
  payload_json?: string;
  project_id?: number;
  status?: string;
  rag?: string;
  ts?: number;
}

interface RealtimeState {
  connected: boolean;
  lastEvent: RealtimeEvent | null;
  reconnectCount: number;
}

const _state = writable<RealtimeState>({ connected: false, lastEvent: null, reconnectCount: 0 });
export const realtimeState = derived(_state, ($s) => $s);

const handlers = new Map<string, Set<EventHandler>>();
let ws: WebSocket | null = null;
let reconnectTimer: ReturnType<typeof setTimeout> | null = null;

/** Connect to the WebSocket server and subscribe to rooms. */
export function connectRealtime(userID: string, rooms: string[] = ['global']) {
  if (typeof window === 'undefined') return;

  const wsBase = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
  const host = window.location.host;
  const roomParams = rooms.map((r) => `room=${encodeURIComponent(r)}`).join('&');
  const url = `${wsBase}//${host}/ws?user_id=${encodeURIComponent(userID)}&${roomParams}`;

  if (ws) {
    ws.close();
    ws = null;
  }

  ws = new WebSocket(url);

  ws.onopen = () => {
    _state.update((s) => ({ ...s, connected: true, reconnectCount: 0 }));
    console.debug('[VoltPM] WebSocket connected');
  };

  ws.onmessage = (evt) => {
    try {
      const event: RealtimeEvent = JSON.parse(evt.data);
      _state.update((s) => ({ ...s, lastEvent: event }));
      dispatch(event);
    } catch {
      // ignore malformed messages
    }
  };

  ws.onerror = (err) => {
    console.warn('[VoltPM] WebSocket error', err);
  };

  ws.onclose = () => {
    _state.update((s) => ({ ...s, connected: false }));
    scheduleReconnect(userID, rooms);
  };
}

function scheduleReconnect(userID: string, rooms: string[]) {
  if (reconnectTimer) clearTimeout(reconnectTimer);
  reconnectTimer = setTimeout(() => {
    _state.update((s) => ({ ...s, reconnectCount: s.reconnectCount + 1 }));
    connectRealtime(userID, rooms);
  }, 3000);
}

function dispatch(event: RealtimeEvent) {
  const type = event.type ?? 'unknown';
  // Fire specific-type handlers
  handlers.get(type)?.forEach((h) => h(event));
  // Fire wildcard handlers
  handlers.get('*')?.forEach((h) => h(event));
}

/** Subscribe to a specific event type. Returns an unsubscribe function. */
export function onEvent(type: string, handler: EventHandler): () => void {
  if (!handlers.has(type)) handlers.set(type, new Set());
  handlers.get(type)!.add(handler);
  return () => handlers.get(type)?.delete(handler);
}

/** Disconnect WebSocket. */
export function disconnectRealtime() {
  if (reconnectTimer) clearTimeout(reconnectTimer);
  ws?.close();
  ws = null;
}
