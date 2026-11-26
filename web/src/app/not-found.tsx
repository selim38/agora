import Link from "next/link";

export default function NotFound() {
  return (
    <div className="py-16 text-center">
      <p className="font-display text-6xl font-semibold text-accent">404</p>
      <h1 className="mt-4 font-display text-2xl font-semibold">Cette page n&apos;existe pas</h1>
      <p className="mt-2 text-muted">L&apos;événement a peut-être été retiré de l&apos;agenda.</p>
      <Link href="/evenements" className="mt-8 inline-block text-accent underline underline-offset-4">
        Retour à l&apos;agenda
      </Link>
    </div>
  );
}
