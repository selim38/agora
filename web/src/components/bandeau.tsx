import type { ReactNode } from "react";

/** Largeur et marges communes à toutes les zones de la page. */
export const contenu = "mx-auto w-full max-w-6xl px-4 sm:px-8";

/**
 * Haut de page sur fond outremer, comme une affiche d'événement. Il prolonge l'en-tête du layout.
 * Les jetons de couleur y changent de valeur (.sur-bandeau dans globals.css).
 */
export function Bandeau({ children, className = "" }: { children: ReactNode; className?: string }) {
  return (
    <div className="sur-bandeau">
      <div className={`${contenu} pb-14 pt-10 sm:pb-16 sm:pt-14 ${className}`}>{children}</div>
    </div>
  );
}

/**
 * Carte posée à cheval sur le bas du bandeau (grand écran) : elle retrouve les couleurs de base,
 * s'aligne sur le bas de la grille et déborde toujours de 8 rem sous le bandeau, quelle que soit
 * sa hauteur. La zone suivante doit garder au moins cette hauteur (min-h-32).
 */
export function ACheval({ children, className = "" }: { children: ReactNode; className?: string }) {
  return <div className={`hors-bandeau relative z-10 lg:-mb-48 lg:self-end ${className}`}>{children}</div>;
}

/** Suite de la page, sur le fond de la salle. */
export function Contenu({ children, className = "" }: { children: ReactNode; className?: string }) {
  return <div className={`${contenu} pt-12 sm:pt-14 lg:min-h-32 ${className}`}>{children}</div>;
}
