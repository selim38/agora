"use client"; // les error boundaries sont des Client Components

import { useEffect } from "react";

export default function EventsError({ error, retry }: { error: unknown; retry: () => void }) {
  useEffect(() => {
    console.error(error);
  }, [error]);

  return (
    <div role="alert" className="mt-10 max-w-xl border-l-4 border-complet pl-6">
      <h2 className="largeur-semi text-2xl font-bold">L&apos;agenda ne répond pas</h2>
      <p className="mt-2 text-brume">Le service des événements est injoignable. Réessayez dans quelques secondes.</p>
      <button
        type="button"
        onClick={() => retry()}
        className="mt-6 rounded-sm bg-outremer px-4 py-2.5 font-semibold text-outremer-encre hover:bg-encre hover:text-salle"
      >
        Réessayer
      </button>
    </div>
  );
}
