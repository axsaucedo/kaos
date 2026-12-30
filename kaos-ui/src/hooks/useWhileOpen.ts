import { useState } from 'react';

/**
 * Hold on to the value that a dialog was opened with. A refresh in the background then
 * neither resets the form nor hands it a newer resourceVersion, so saving over somebody
 * else's change is refused by the API server.
 */
export function useWhileOpen<T>(value: T, open: boolean): T {
  const [held, setHeld] = useState(value);
  if (!open && held !== value) setHeld(value);
  return open ? held : value;
}
