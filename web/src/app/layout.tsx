import type { Metadata } from "next";
import { Archivo } from "next/font/google";
import Link from "next/link";
import { Suspense } from "react";
import { AccountNav } from "@/components/account-nav";
import { contenu } from "@/components/bandeau";
import "./globals.css";

// Une seule famille variable, chargée avec son axe de largeur (wdth) : voir globals.css.
const archivo = Archivo({ variable: "--font-archivo", subsets: ["latin"], axes: ["wdth"] });

export const metadata: Metadata = {
  title: { default: "Agora, les événements du réseau", template: "%s · Agora" },
  description:
    "Agenda des conférences, ateliers et afterworks d'un réseau de membres, avec inscription et places comptées en direct.",
};

export default function RootLayout({ children }: LayoutProps<"/">) {
  return (
    <html lang="fr" className={`${archivo.variable} h-full antialiased`}>
      <body className="flex min-h-full flex-col font-sans">
        <a
          href="#contenu"
          className="sr-only focus:not-sr-only focus:absolute focus:left-4 focus:top-4 focus:z-10 focus:bg-papier focus:px-3 focus:py-2"
        >
          Aller au contenu
        </a>
        {/* L'en-tête est posé sur le bandeau ; chaque page le prolonge avec son propre <Bandeau>. */}
        <div className="sur-bandeau">
          <header className={`${contenu} flex items-center justify-between gap-6 pt-6`}>
            <Link href="/" className="largeur-etendue text-2xl font-black tracking-tight" aria-label="Agora, accueil">
              Agora
            </Link>
            <nav aria-label="Navigation principale" className="flex items-center gap-6 text-sm font-medium">
              <Link href="/evenements" className="decoration-2 underline-offset-4 hover:underline">
                Agenda
              </Link>
              {/* Lit le cookie de session : rendu à la requête, derrière Suspense, sans bloquer le reste. */}
              <Suspense fallback={null}>
                <AccountNav />
              </Suspense>
            </nav>
          </header>
        </div>
        <main id="contenu" className="flex-1 pb-20">
          {children}
        </main>
        <footer className="pied">
          <p className={`${contenu} py-8 text-sm`}>
            Projet de démonstration : les événements, les lieux et les membres sont fictifs.{" "}
            <a href="https://github.com/selim38/agora" className="underline underline-offset-4 hover:text-encre">
              Code source sur GitHub
            </a>
          </p>
        </footer>
      </body>
    </html>
  );
}
