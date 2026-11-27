import Link from "next/link";
import { Bandeau } from "@/components/bandeau";
import { SeatMap } from "@/components/seat-map";

export default function NotFound() {
  return (
    <Bandeau className="grid items-center gap-12 lg:grid-cols-2 lg:pb-24">
      <div>
        <h1 className="largeur-etendue text-[clamp(2.4rem,5vw,3.8rem)] font-extrabold leading-none tracking-tight">
          Cette salle est vide.
        </h1>
        <p className="mt-4 max-w-md text-lg text-brume">
          La page demandée n&apos;existe pas, ou l&apos;événement a été retiré de l&apos;agenda.
        </p>
        <Link
          href="/evenements"
          className="mt-8 inline-block rounded-sm bg-outremer px-5 py-3 font-semibold text-outremer-encre hover:bg-encre hover:text-salle"
        >
          Voir l&apos;agenda
        </Link>
      </div>
      <div className="flex justify-center">
        <SeatMap capacity={48} taken={0} seed="404" size="xl" />
      </div>
    </Bandeau>
  );
}
