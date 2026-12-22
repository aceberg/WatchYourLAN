async function request(path: string, options?: RequestInit) {
  const response = await fetch('/api/' + path, options);
  if (!response.ok) throw new Error('WatchYourLAN: ' + response.status);
  return response.json();
}

export const apiGetAllHosts = () => request('all');
export const apiGetHost = (id: string) => request('host/' + id);
export const apiDelHost = (id: number) => request('host/' + id, { method: 'DELETE' });
export const apiEditHost = (id: number, name: string, known: string) =>
  request('host/' + id, {
    method: 'PATCH',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(known === 'toggle' ? { toggle: true } : { name }),
  });
export const apiGetHistory = (mac: string) => request('history/' + mac);
export const apiGetHistoryByDate = (mac: string, date: string) =>
  request('history/' + mac + '/' + date);
