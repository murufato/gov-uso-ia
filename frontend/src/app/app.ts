import { Component, inject, signal } from '@angular/core';
import { CurrencyPipe, DatePipe, DecimalPipe, KeyValuePipe } from '@angular/common';
import { HttpErrorResponse } from '@angular/common/http';
import { FormsModule } from '@angular/forms';
import { firstValueFrom } from 'rxjs';

import { DeveloperSelect } from './developer-select/developer-select';
import { Summary, UsageEvent } from './model';
import { formatMonth } from './month-label';
import { MonthPicker } from './month-picker/month-picker';
import { ToolUnitPipe } from './tool-unit';
import { Usage } from './usage';

@Component({
  selector: 'app-root',
  imports: [FormsModule, CurrencyPipe, DatePipe, DecimalPipe, KeyValuePipe, ToolUnitPipe, DeveloperSelect, MonthPicker],
  styleUrl: './app.css',
  templateUrl: './app.html',
  host: { '[class.dark]': 'dark()' },
})
export class App {
  private readonly usage = inject(Usage);

  // campos do formulário
  protected readonly developerId = signal('');
  protected readonly month = signal(new Date().toISOString().slice(0, 7));
  protected readonly developers = signal<string[]>([]);

  // estado da tela
  protected readonly loading = signal(false);
  protected readonly error = signal('');
  protected readonly searched = signal(false);
  protected readonly summary = signal<Summary | null>(null);
  protected readonly events = signal<UsageEvent[]>([]);

  // filtros da última busca; as mensagens usam estes e não os campos,
  // senão trocar o mês sem clicar em Buscar mudaria o texto do resultado antigo
  protected readonly query = signal({ developer: '', month: '' });
  protected readonly formatMonth = formatMonth;

  constructor() {
    this.loadDevelopers();
  }

  // recarrega toda vez que a lista abre, assim aparece quem entrou depois, como no seed
  protected async loadDevelopers() {
    try {
      const resp = await firstValueFrom(this.usage.getDevelopers());
      this.developers.set(resp.items);
    } catch {
      // sem a lista o campo continua aceitando texto livre, então não mostra erro
    }
  }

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

    const month = this.month();
    this.query.set({ developer: dev, month });
    this.loading.set(true);
    this.error.set('');
    this.summary.set(null);
    this.events.set([]);

    try {
      const [summary, events] = await Promise.all([
        this.loadSummary(dev, month),
        this.loadEvents(dev),
      ]);
      this.summary.set(summary);
      this.events.set(events);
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
      if (isNotFound(err)) {
        return null;
      }
      throw err;
    }
  }

  // 404 na lista quer dizer developer sem eventos
  private async loadEvents(dev: string): Promise<UsageEvent[]> {
    try {
      const resp = await firstValueFrom(this.usage.getEvents(dev));
      return resp.items;
    } catch (err) {
      if (isNotFound(err)) {
        return [];
      }
      throw err;
    }
  }
}

function isNotFound(err: unknown): boolean {
  return err instanceof HttpErrorResponse && err.status === 404;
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