import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';

import { DevelopersResponse, EventsResponse, Summary } from './model';

@Injectable({ providedIn: 'root' })
export class Usage {
  private readonly http = inject(HttpClient);

  getDevelopers(): Observable<DevelopersResponse> {
    return this.http.get<DevelopersResponse>('/developers');
  }

  getSummary(developerId: string, month: string): Observable<Summary> {
    return this.http.get<Summary>(`/developers/${encodeURIComponent(developerId)}/summary`, {
      params: { month },
    });
  }

  getEvents(developerId: string, limit = 20): Observable<EventsResponse> {
    return this.http.get<EventsResponse>(`/developers/${encodeURIComponent(developerId)}/events`, {
      params: { limit },
    });
  }
}