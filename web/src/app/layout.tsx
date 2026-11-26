import type { Metadata } from "next";
import { Fraunces, Geist } from "next/font/google";
import Link from "next/link";
import { Suspense } from "react";
import { AccountNav } from "@/components/account-nav";
import "./globals.css";

const geist = Geist({ variable: "--font-geist-sans", subsets: ["latin"] });
const fraunces = Fraunces({ variable: "--font-fraunces", subsets: ["latin"] });

export const metadata: Metadata = {
  title: { default: "Agora · événements business pour membres", template: "%s · Agora" },
  description:
    "Agora rassemble l'agenda des événements business d'un réseau de membres : conférences, ateliers, afterworks.",
};

export default function RootLayout({ children }: LayoutProps<"/">) {
  return (
    <html lang="fr" className={`${geist.variable} ${fraunces.variable} h-full antialiased`}>
      <body className="flex min-h-full flex-col font-sans">
        <a
          href="#contenu"
          className="sr-only focus:not-sr-only focus:absolute focus:left-4 focus:top-4 focus:rounded focus:bg-surface focus:px-3 focus:py-2"
        >
          Aller au contenu
        </a>
        <header className="border-b border-line">
          <div className="mx-auto flex max-w-5xl items-center justify-between gap-6 px-4 py-4 sm:px-6">
            <Link href="/" className="font-display text-2xl font-semibold tracking-tight">
              Agora
            </Link>
            <nav aria-label="Navigation principale" className="flex items-center gap-5 text-sm">
              <Link href="/evenements" className="hover:text-accent">
                Agenda
              </Link>
              {/* Lit le cookie de session : rendu à la requête, derrière Suspense, sans bloquer le reste de la page. */}
              <Suspense fallback={null}>
                <AccountNav />
              </Suspense>
            </nav>
          </div>
        </header>
        <main id="contenu" className="mx-auto w-full max-w-5xl flex-1 px-4 py-10 sm:px-6">
          {children}
        </main>
        <footer className="border-t border-line">
          <p className="mx-auto max-w-5xl px-4 py-6 text-sm text-muted sm:px-6">
            Agora est un projet de démonstration : les événements, lieux et membres sont fictifs.
          </p>
        </footer>
      </body>
    </html>
  );
}
