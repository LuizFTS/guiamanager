export function formatMoneyBRL(centavos: number): string {
  const value = (centavos || 0) / 100;
  return new Intl.NumberFormat('pt-BR', {
    style: 'currency',
    currency: 'BRL',
  }).format(value);
}

export function formatMoneyInput(centavos: number): string {
  const safe = centavos || 0;
  return (safe / 100).toFixed(2).replace('.', ',');
}

export function formatPeriodoBR(periodo: string): string {
  const match = /^(\d{4})-(\d{2})$/.exec((periodo || '').trim());
  if (!match) return periodo || '-';
  return `${match[2]}/${match[1]}`;
}

export function formatDateBR(dateStr: string): string {
  const match = /^(\d{4})-(\d{2})-(\d{2})$/.exec((dateStr || '').trim());
  if (!match) return dateStr || '-';
  return `${match[3]}/${match[2]}/${match[1]}`;
}

export function formatCNPJ(cnpj: string): string {
  const d = (cnpj || '').replace(/\D/g, '');
  if (d.length !== 14) return cnpj || '-';
  return `${d.slice(0, 2)}.${d.slice(2, 5)}.${d.slice(5, 8)}/${d.slice(8, 12)}-${d.slice(12)}`;
}

export function formatTimestamp(iso: string): string {
  if (!iso) return '-';
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return new Intl.DateTimeFormat('pt-BR', {
    dateStyle: 'short',
    timeStyle: 'medium',
  }).format(d);
}

export function formatDuration(ms: number): string {
  if (!ms || ms < 0) return '-';
  if (ms < 1000) return `${ms} ms`;
  const secs = ms / 1000;
  if (secs < 60) return `${secs.toFixed(1).replace('.', ',')} s`;
  const m = Math.floor(secs / 60);
  const s = Math.round(secs % 60);
  return `${m}m ${s.toString().padStart(2, '0')}s`;
}

export function statusLabel(status: string): string {
  switch (status) {
    case 'pending':
      return 'Pendente';
    case 'running':
      return 'Em andamento';
    case 'success':
      return 'Concluída';
    case 'error':
      return 'Erro';
    case 'cancelled':
      return 'Cancelada';
    case 'valid':
      return 'Válida';
    case 'duplicate':
      return 'Duplicada';
    default:
      return status || '-';
  }
}

export function errorMessage(err: unknown): string {
  if (typeof err === 'string') return err;
  if (err && typeof err === 'object' && 'message' in err) {
    return String((err as { message: unknown }).message);
  }
  return 'Ocorreu um erro inesperado.';
}

export function currentPeriodoYYYYMM(): string {
  const now = new Date();
  return `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, '0')}`;
}

export function currentDateYYYYMMDD(): string {
  const now = new Date();
  return `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, '0')}-${String(now.getDate()).padStart(2, '0')}`;
}

export function splitDocText(raw: string): string[] {
  return (raw || '')
    .split(/[,;\n\r\t]+/)
    .map((v) => v.trim())
    .filter((v) => v.length > 0);
}
