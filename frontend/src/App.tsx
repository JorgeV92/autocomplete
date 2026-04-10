import { useEffect, useMemo, useRef, useState } from 'react';
import { fetchSuggestions, type Suggestion } from './api';

const EXAMPLES = ['aut', 'graph', 'comp', 'dyn', 'type'];

function highlightMatch(text: string, query: string) {
  if (!query.trim()) {
    return <>{text}</>;
  }

  const lowerText = text.toLowerCase();
  const lowerQuery = query.toLowerCase();
  const index = lowerText.indexOf(lowerQuery);

  if (index === -1) {
    return <>{text}</>;
  }

  const before = text.slice(0, index);
  const match = text.slice(index, index + query.length);
  const after = text.slice(index + query.length);

  return (
    <>
      {before}
      <mark>{match}</mark>
      {after}
    </>
  );
}

export default function App() {
  const [query, setQuery] = useState('');
  const [suggestions, setSuggestions] = useState<Suggestion[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [selectedIndex, setSelectedIndex] = useState(-1);
  const [isOpen, setIsOpen] = useState(false);
  const abortRef = useRef<AbortController | null>(null);

  useEffect(() => {
    const trimmed = query.trim();
    setSelectedIndex(-1);

    if (!trimmed) {
      setSuggestions([]);
      setError('');
      setIsOpen(false);
      abortRef.current?.abort();
      return;
    }

    setLoading(true);
    setError('');

    const controller = new AbortController();
    abortRef.current?.abort();
    abortRef.current = controller;

    const timer = window.setTimeout(async () => {
      try {
        const next = await fetchSuggestions(trimmed, controller.signal);
        setSuggestions(next);
        setIsOpen(true);
      } catch (err) {
        if ((err as Error).name !== 'AbortError') {
          setError('Could not load suggestions. Is the Go backend running?');
          setSuggestions([]);
          setIsOpen(true);
        }
      } finally {
        setLoading(false);
      }
    }, 180);

    return () => {
      window.clearTimeout(timer);
      controller.abort();
    };
  }, [query]);

  const activeSuggestion = useMemo(() => {
    if (selectedIndex < 0 || selectedIndex >= suggestions.length) {
      return null;
    }
    return suggestions[selectedIndex];
  }, [selectedIndex, suggestions]);

  function commitSuggestion(value: string) {
    setQuery(value);
    setIsOpen(false);
    setSelectedIndex(-1);
  }

  function handleKeyDown(event: React.KeyboardEvent<HTMLInputElement>) {
    if (!isOpen || suggestions.length === 0) {
      return;
    }

    if (event.key === 'ArrowDown') {
      event.preventDefault();
      setSelectedIndex((current) => (current + 1) % suggestions.length);
      return;
    }

    if (event.key === 'ArrowUp') {
      event.preventDefault();
      setSelectedIndex((current) => (current <= 0 ? suggestions.length - 1 : current - 1));
      return;
    }

    if (event.key === 'Enter' && activeSuggestion) {
      event.preventDefault();
      commitSuggestion(activeSuggestion.text);
      return;
    }

    if (event.key === 'Escape') {
      setIsOpen(false);
      setSelectedIndex(-1);
    }
  }

  return (
    <main className="page-shell">
      <section className="search-card">
        <div className="brand">autocomplete</div>
        <h1>Google-style search suggestions in Go + TypeScript</h1>
        <p className="subtitle">
          Start typing to fetch ranked completions from the Go backend.
        </p>

        <div className={`search-box ${isOpen ? 'search-box-open' : ''}`}>
          <input
            value={query}
            onChange={(event) => setQuery(event.target.value)}
            onFocus={() => setIsOpen(suggestions.length > 0 || Boolean(error))}
            onKeyDown={handleKeyDown}
            placeholder="Search topics, docs, products, or commands"
            aria-label="Search"
          />
          <button type="button" onClick={() => setQuery('')} aria-label="Clear search">
            Clear
          </button>
        </div>

        <div className="example-row">
          {EXAMPLES.map((example) => (
            <button key={example} type="button" className="example-chip" onClick={() => setQuery(example)}>
              {example}
            </button>
          ))}
        </div>

        {(loading || isOpen) && (
          <div className="results-panel">
            {loading && <div className="status-row">Loading suggestions…</div>}
            {!loading && error && <div className="status-row error-row">{error}</div>}
            {!loading && !error && suggestions.length === 0 && query.trim() && (
              <div className="status-row">No suggestions found.</div>
            )}
            {!loading && !error && suggestions.length > 0 && (
              <ul className="suggestion-list" role="listbox">
                {suggestions.map((item, index) => (
                  <li key={item.text}>
                    <button
                      type="button"
                      className={`suggestion-item ${index === selectedIndex ? 'suggestion-item-active' : ''}`}
                      onMouseEnter={() => setSelectedIndex(index)}
                      onMouseDown={(event) => {
                        event.preventDefault();
                        commitSuggestion(item.text);
                      }}
                    >
                      <span>{highlightMatch(item.text, query)}</span>
                      <span className="meta">score {item.score}</span>
                    </button>
                  </li>
                ))}
              </ul>
            )}
          </div>
        )}
      </section>
    </main>
  );
}
