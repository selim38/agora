"use client"; // les error boundaries sont des Client Components

import { useEffect } from "react";

export default function EventsError({ error, retry }: { error: unknown; retry: () => void }) {
  useEffect(() => {
    console.error(error);
  }, [error]);

  return (
    <div role="alert" className="rounded-lg border border-danger bg-danger-soft p-8">
      <h2 className="font-display text-xl font-semibold">L&apos;agenda est momentanément indisponible</h2>
      <p className="mt-2 text-muted">Le service des événements ne répond pas. Réessayez dans quelques instants.</p>
      <button
        type="button"
        onClick={() => retry()}
        className="mt-5 rounded-md bg-accent px-4 py-2 font-medium text-accent-ink hover:opacity-90"
      >
        Réessayer
      </button>
    </div>
  );
}
