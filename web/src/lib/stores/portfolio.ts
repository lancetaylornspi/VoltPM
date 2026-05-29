/**
 * Portfolio store — writable reactive state for the portfolio dashboard.
 * Updated by API calls and real-time WebSocket events.
 */
import { writable, derived } from 'svelte/store';
import type { Portfolio, Program, Project } from '$api/client';
import { onEvent } from './realtime';

interface PortfolioState {
  portfolios: Portfolio[];
  selectedPortfolio: Portfolio | null;
  programs: Program[];
  loading: boolean;
  error: string | null;
}

const initial: PortfolioState = {
  portfolios: [],
  selectedPortfolio: null,
  programs: [],
  loading: false,
  error: null
};

const _store = writable<PortfolioState>(initial);

export const portfolioStore = derived(_store, ($s) => $s);

export const portfolioActions = {
  setPortfolios(portfolios: Portfolio[]) {
    _store.update((s) => ({ ...s, portfolios, loading: false, error: null }));
  },
  setSelectedPortfolio(portfolio: Portfolio, programs: Program[]) {
    _store.update((s) => ({ ...s, selectedPortfolio: portfolio, programs, loading: false }));
  },
  setLoading(loading: boolean) {
    _store.update((s) => ({ ...s, loading }));
  },
  setError(error: string) {
    _store.update((s) => ({ ...s, error, loading: false }));
  },
  /** Apply a real-time project update to the in-memory state */
  applyProjectUpdate(projectID: number, status: string, rag: string) {
    _store.update((s) => {
      const programs = s.programs.map((pg) => ({
        ...pg,
        projects: pg.projects.map((pr) =>
          pr.id === projectID
            ? {
                ...pr,
                status,
                health: pr.health
                  ? { ...pr.health, overall_rag: rag as 'green' | 'amber' | 'red' }
                  : undefined
              }
            : pr
        )
      }));
      return { ...s, programs };
    });
  }
};

// Wire real-time events to store updates
if (typeof window !== 'undefined') {
  onEvent('project.status_updated', (evt) => {
    if (evt.project_id && evt.status && evt.rag) {
      portfolioActions.applyProjectUpdate(evt.project_id, evt.status, evt.rag);
    }
  });
}
