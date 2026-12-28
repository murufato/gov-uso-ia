import { ApplicationConfig, LOCALE_ID, provideBrowserGlobalErrorListeners } from '@angular/core';
import { provideHttpClient } from '@angular/common/http';
import { registerLocaleData } from '@angular/common';
import localePt from '@angular/common/locales/pt';

// carrega as regras do português (vírgula decimal, ponto de milhar, nomes de mês)
registerLocaleData(localePt);

export const appConfig: ApplicationConfig = {
  providers: [
    provideBrowserGlobalErrorListeners(),
    provideHttpClient(),
    // os pipes currency, number e date passam a formatar no padrão brasileiro
    { provide: LOCALE_ID, useValue: 'pt-BR' },
  ]
};
