import { FormEvent, useMemo, useState } from 'react';
import { createItinerary } from './api';
import type { Itinerary } from './types';

const interestOptions = ['history', 'food', 'nature', 'art', 'shopping', 'nightlife'];

export default function App() {
  const [destination, setDestination] = useState('Boston');
  const [days, setDays] = useState(2);
  const [interests, setInterests] = useState<string[]>(['history', 'food']);
  const [itinerary, setItinerary] = useState<Itinerary | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  const shareUrl = useMemo(() => {
    if (!itinerary) return '';
    return `${window.location.origin}?trip=${itinerary.id}`;
  }, [itinerary]);

  function toggleInterest(value: string) {
    setInterests((current) =>
      current.includes(value) ? current.filter((item) => item !== value) : [...current, value]
    );
  }

  async function submit(event: FormEvent) {
    event.preventDefault();
    setLoading(true);
    setError('');
    try {
      const generated = await createItinerary({ destination, days, interests });
      setItinerary(generated);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Something went wrong');
    } finally {
      setLoading(false);
    }
  }

  async function copyShareLink() {
    await navigator.clipboard.writeText(shareUrl);
  }

  return (
    <main>
      <section className="hero">
        <div>
          <span className="eyebrow">PLAN LESS · EXPLORE MORE</span>
          <h1>Your next trip, organized in seconds.</h1>
          <p>Generate a practical day-by-day itinerary and carry it on the web or mobile app.</p>
        </div>
        <form className="planner" onSubmit={submit}>
          <label>
            Destination
            <input value={destination} onChange={(e) => setDestination(e.target.value)} required />
          </label>
          <label>
            Number of days
            <input
              type="number"
              min="1"
              max="7"
              value={days}
              onChange={(e) => setDays(Number(e.target.value))}
            />
          </label>
          <fieldset>
            <legend>Interests</legend>
            <div className="chips">
              {interestOptions.map((interest) => (
                <button
                  className={interests.includes(interest) ? 'chip active' : 'chip'}
                  type="button"
                  key={interest}
                  onClick={() => toggleInterest(interest)}
                >
                  {interest}
                </button>
              ))}
            </div>
          </fieldset>
          <button className="primary" disabled={loading}>
            {loading ? 'Building your trip…' : 'Generate itinerary'}
          </button>
          {error && <p className="error">{error}</p>}
        </form>
      </section>

      {itinerary && (
        <section className="results">
          <header className="results-header">
            <div>
              <span className="eyebrow">ITINERARY #{itinerary.id.slice(0, 8)}</span>
              <h2>{itinerary.days} days in {itinerary.destination}</h2>
            </div>
            <button className="secondary" onClick={copyShareLink}>Copy share link</button>
          </header>

          <div className="days">
            {itinerary.plans.map((plan) => (
              <article className="day-card" key={plan.day}>
                <h3>{plan.title}</h3>
                {plan.stops.map((stop) => (
                  <div className="stop" key={`${plan.day}-${stop.startTime}`}>
                    <div className="time">{stop.startTime}<br/><span>{stop.endTime}</span></div>
                    <div>
                      <div className="stop-heading">
                        <strong>{stop.place.name}</strong>
                        {stop.place.rating ? <span>★ {stop.place.rating.toFixed(1)}</span> : null}
                      </div>
                      <p>{stop.place.category} · {stop.place.address}</p>
                      <small>{stop.notes}</small>
                    </div>
                  </div>
                ))}
              </article>
            ))}
          </div>
        </section>
      )}
    </main>
  );
}
