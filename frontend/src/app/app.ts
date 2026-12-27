import { Component, computed, inject } from '@angular/core';
import { RouterLink, RouterLinkActive, RouterOutlet } from '@angular/router';
import { WailsClient } from './core/wails-client';
import { formatDuration } from './core/formatters';

@Component({
  selector: 'app-root',
  imports: [RouterOutlet, RouterLink, RouterLinkActive],
  templateUrl: './app.html',
  styleUrl: './app.scss',
})
export class App {
  protected readonly client = inject(WailsClient);
  protected readonly appInfo = this.client.appInfo;
  protected readonly batch = this.client.batchProgress;
  protected readonly toasts = this.client.toasts;

  protected readonly progressPct = computed(() => {
    const b = this.batch();
    if (!b || b.total <= 0) return 0;
    return Math.round((b.completed / b.total) * 100);
  });

  protected readonly elapsedText = computed(() => {
    const b = this.batch();
    return b ? formatDuration(b.elapsedMs) : '';
  });

  constructor() {
    this.client.init();
  }

  protected async cancelBatch(): Promise<void> {
    try {
      await this.client.cancelGeneration();
    } catch (err) {
      this.client.notifyError(err);
    }
  }
}
