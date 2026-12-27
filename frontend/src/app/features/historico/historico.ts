import { Component, OnInit, effect, inject, signal, untracked } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { model } from '../../../../wailsjs/go/models';
import { WailsClient } from '../../core/wails-client';
import { formatDuration, formatPeriodoBR, formatTimestamp, statusLabel } from '../../core/formatters';

@Component({
  selector: 'app-historico',
  imports: [FormsModule],
  templateUrl: './historico.html',
  styleUrl: './historico.scss',
})
export class Historico implements OnInit {
  private readonly client = inject(WailsClient);

  protected readonly logs = signal<model.GenerationLog[]>([]);
  protected readonly loading = signal(false);
  protected readonly search = signal('');
  protected readonly statusFilter = signal('');
  protected readonly expandedId = signal<number | null>(null);

  protected readonly formatTimestamp = formatTimestamp;
  protected readonly formatDuration = formatDuration;
  protected readonly formatPeriodoBR = formatPeriodoBR;
  protected readonly statusLabel = statusLabel;

  constructor() {
    effect(() => {
      const version = this.client.dataVersion();
      if (version === 0) return;
      untracked(() => void this.reload());
    });
  }

  ngOnInit(): void {
    void this.reload();
  }

  protected async reload(): Promise<void> {
    if (!this.client.isDesktopRuntime) return;
    this.loading.set(true);
    try {
      const rows = await this.client.listLogs({
        search: this.search(),
        status: this.statusFilter(),
        limit: 250,
      });
      this.logs.set(rows);
    } catch (err) {
      this.client.notifyError(err);
    } finally {
      this.loading.set(false);
    }
  }

  protected toggleExpand(id: number): void {
    this.expandedId.update((curr) => (curr === id ? null : id));
  }

  protected async openPDF(path: string, event: Event): Promise<void> {
    event.stopPropagation();
    try {
      await this.client.openPath(path);
    } catch (err) {
      this.client.notifyError(err);
    }
  }

  protected async openFolder(path: string, event: Event): Promise<void> {
    event.stopPropagation();
    try {
      await this.client.openContainingFolder(path);
    } catch (err) {
      this.client.notifyError(err);
    }
  }
}
