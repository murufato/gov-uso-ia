import { Component, inject, signal } from '@angular/core';
import { CurrencyPipe, DatePipe, DecimalPipe, KeyValuePipe } from '@angular/common';
import { HttpErrorResponse } from '@angular/common/http';
import { FormsModule } from '@angular/forms';
import { firstValueFrom } from 'rxjs';

import { Summary, UsageEvent } from './model';
import { Usage } from './usage';

@Component({
  selector: 'app-root',
  imports: [FormsModule, CurrencyPipe, DatePipe, DecimalPipe, KeyValuePipe],
  styleUrl: './app.css',
  templateUrl: './app.html',
  host: { '[class.dark]': 'dark()' },
})
export class App {
  private readonly usage = inject(Usage);

  // campos do formulário
  protected readonly developerId = signal('');
  protected readonly month = signal(new Date().toISOString().slice(0, 7));

  // estado da tela
  protected readonly loading = signal(false);
  protected readonly error = signal('');
  protected readonly searched = signal(false);
  protected readonly summary = signal<Summary | null>(null);
  protected readonly events = signal<UsageEvent[]>([]);

  // tema: lembra a escolha no navegador
  protected readonly dark = signal(localStorage.getItem('tema') === 'escuro');

  protected toggleTheme() {
    this.dark.update((d) => !d);
    localStorage.setItem('tema', this.dark() ? 'escuro' : 'claro');
  }

  protected async search() {
    const dev = this.developerId().trim();
    if (dev === '') {
      this.error.set('Informe o developer_id');
      return;
    }

    this.loading.set(true);
    this.error.set('');
    this.summary.set(null);
    this.events.set([]);

    try {
      const [summary, events] = await Promise.all([
        this.loadSummary(dev, this.month()),
        firstValueFrom(this.usage.getEvents(dev)),
      ]);
      this.summary.set(summary);
      this.events.set(events.items);
    } catch (err) {
      this.error.set(errorMessage(err));
    } finally {
      this.loading.set(false);
      this.searched.set(true);
    }
  }

  // 404 no resumo quer dizer sem dados no mês, não é erro
  private async loadSummary(dev: string, month: string): Promise<Summary | null> {
    try {
      return await firstValueFrom(this.usage.getSummary(dev, month));
    } catch (err) {
      if (err instanceof HttpErrorResponse && err.status === 404) {
        return null;
      }
      throw err;
    }
  }
}

function errorMessage(err: unknown): string {
  if (err instanceof HttpErrorResponse) {
    if (err.status === 0) {
      return 'API indisponível';
    }
    return err.error?.error ?? `Erro ${err.status}`;
  }
  return 'Erro inesperado';
}