#!/usr/bin/env bash
# Test de fumée : vérifie qu'une plateforme lancée avec docker compose répond de bout en bout.
# Usage : ./scripts/smoke-test.sh   (après docker compose up)
set -euo pipefail

EVENTS=${EVENTS_URL:-http://localhost:8081}
MEMBERS=${MEMBERS_URL:-http://localhost:8082}
WEB=${WEB_URL:-http://localhost:3000}
PROMETHEUS=${PROMETHEUS_URL:-http://localhost:9090}
NATS=${NATS_MONITOR_URL:-http://localhost:8222}
MAILPIT=${MAILPIT_URL:-http://localhost:8025}
ADMIN_KEY=${ADMIN_API_KEY:-cle-admin-locale-a-changer}
SERVICE_KEY=${SERVICE_API_KEY:-cle-service-locale-a-changer}

pass() { printf '  ok  %s\n' "$1"; }
fail() { printf '  ÉCHEC  %s\n' "$1" >&2; exit 1; }

echo "Services"
curl -fsS "$EVENTS/readyz" >/dev/null && pass "events prêt" || fail "events ne répond pas"
curl -fsS "$MEMBERS/readyz" >/dev/null && pass "members prêt" || fail "members ne répond pas"

echo "Données de démonstration"
count=$(curl -fsS "$EVENTS/events?upcoming=true" | grep -o '"id"' | wc -l | tr -d ' ')
[ "$count" -ge 1 ] && pass "$count événements à venir" || fail "aucun événement à venir"
event_id=$(curl -fsS "$EVENTS/events?upcoming=true" | sed -E 's/^\[\{"id":"([0-9a-f]+)".*/\1/')
grouped=$(curl -fsS "$EVENTS/events?ids=$event_id" | grep -o '"id"' | wc -l | tr -d ' ')
[ "$grouped" = 1 ] && pass "lecture groupée par identifiants" || fail "lecture groupée : $grouped événement(s), 1 attendu"

echo "Parcours membre"
session=$(curl -fsS -X POST "$MEMBERS/auth/login" -H 'Content-Type: application/json' \
  -d '{"email":"demo@agora.test","password":"agora-demo-2026"}')
token=$(sed -E 's/.*"token":"([^"]+)".*/\1/' <<<"$session")
refresh=$(sed -E 's/.*"refreshToken":"([^"]+)".*/\1/' <<<"$session")
[ -n "$token" ] && pass "connexion du compte de démo" || fail "connexion impossible"

status=$(curl -s -o /dev/null -w '%{http_code}' -X POST "$MEMBERS/auth/refresh" \
  -H 'Content-Type: application/json' -d "{\"refreshToken\":\"$refresh\"}")
[ "$status" = 200 ] && pass "rafraîchissement de la session" || fail "rafraîchissement : statut $status"
status=$(curl -s -o /dev/null -w '%{http_code}' -X POST "$MEMBERS/auth/refresh" \
  -H 'Content-Type: application/json' -d "{\"refreshToken\":\"$refresh\"}")
[ "$status" = 401 ] && pass "jeton de rafraîchissement rejoué : 401" || fail "jeton rejoué : statut $status"

status=$(curl -s -o /dev/null -w '%{http_code}' -X POST "$MEMBERS/me/registrations" \
  -H "Authorization: Bearer $token" -H 'Content-Type: application/json' -d "{\"eventId\":\"$event_id\"}")
{ [ "$status" = 201 ] || [ "$status" = 409 ]; } && pass "inscription à un événement ($status)" || fail "inscription : statut $status"

# On lit toute la réponse avant de chercher dedans : avec pipefail, « curl | grep -q » peut échouer
# quand grep s'arrête avant la fin du flux (curl ne peut plus écrire et sort en erreur).
recs=$(curl -fsS "$MEMBERS/me/recommendations" -H "Authorization: Bearer $token")
grep -q '"recommendations"' <<<"$recs" && pass "recommandations" || fail "recommandations"

me=$(curl -fsS "$MEMBERS/me" -H "Authorization: Bearer $token")
grep -q '"isAdmin":false' <<<"$me" && pass "le compte de démo n'est pas administrateur" || fail "compte de démo : $me"
admin=$(curl -fsS -X POST "$MEMBERS/auth/login" -H 'Content-Type: application/json' \
  -d '{"email":"admin@agora.test","password":"agora-admin-2026"}')
grep -q '"isAdmin":true' <<<"$admin" && pass "connexion du compte d'administration" || fail "compte d'administration absent"

status=$(curl -s -o /dev/null -w '%{http_code}' "$MEMBERS/me")
[ "$status" = 401 ] && pass "route protégée sans jeton : 401" || fail "route protégée : statut $status"

member_id=$(sed -E 's/^\{"id":"([0-9a-f]+)".*/\1/' <<<"$me")
contact=$(curl -fsS "$MEMBERS/internal/members/$member_id/contact" -H "X-Service-Key: $SERVICE_KEY")
grep -q '"email":"demo@agora.test"' <<<"$contact" && pass "contact d'un membre lu avec la clé de service" || fail "contact : $contact"
status=$(curl -s -o /dev/null -w '%{http_code}' "$MEMBERS/internal/members/$member_id/contact" -H "Authorization: Bearer $token")
[ "$status" = 401 ] && pass "contact sans clé de service : 401" || fail "contact sans clé : statut $status"

echo "Place attribuée depuis la liste d'attente"
messages() { curl -fsS "$NATS/jsz" | sed -nE 's/^  "messages": ([0-9]+).*/\1/p'; }
signup() { # crée un membre et affiche son jeton d'accès
  curl -fsS -X POST "$MEMBERS/members" -H 'Content-Type: application/json' \
    -d "{\"email\":\"$1-$RANDOM$RANDOM@agora.test\",\"password\":\"agora-fumee-2026\",\"firstName\":\"Test\",\"lastName\":\"Fumée\"}" \
    | sed -E 's/.*"token":"([^"]+)".*/\1/'
}
book() {
  curl -fsS -o /dev/null -X POST "$MEMBERS/me/registrations" -H "Authorization: Bearer $1" \
    -H 'Content-Type: application/json' -d "{\"eventId\":\"$small_id\",\"waitlist\":true}"
}
before=$(messages)
small_id=$(curl -fsS -X POST "$EVENTS/events" -H "X-Admin-Key: $ADMIN_KEY" -H 'Content-Type: application/json' \
  -d '{"title":"Test de fumée","description":"Une seule place","startsAt":"2099-01-01T18:00:00Z","endsAt":"2099-01-01T19:00:00Z","venue":"Salle test","city":"Luxembourg","capacity":1,"tags":["tech"]}' \
  | sed -E 's/^\{"id":"([0-9a-f]+)".*/\1/')
first=$(signup premier) && second=$(signup second)
book "$first" && book "$second"
curl -fsS -o /dev/null -X DELETE "$MEMBERS/me/registrations/$small_id" -H "Authorization: Bearer $first"
# Le relais lit la boîte d'envoi toutes les 2 s.
for _ in $(seq 15); do
  after=$(messages)
  [ "$after" -gt "$before" ] && break
  sleep 1
done
[ "$after" -gt "$before" ] && pass "annonce publiée dans NATS" || fail "aucune annonce dans NATS"
# notifications cherche la file toutes les 10 s tant que members n'a rien publié.
address=$(curl -fsS "$MEMBERS/me" -H "Authorization: Bearer $second" | sed -E 's/.*"email":"([^"]+)".*/\1/')
for _ in $(seq 30); do
  mail=$(curl -fsS "$MAILPIT/api/v1/search?query=to:$address")
  grep -q "Une place s'est libérée : Test de fumée" <<<"$mail" && break
  sleep 1
done
grep -q "Une place s'est libérée : Test de fumée" <<<"$mail" && pass "membre promu prévenu par e-mail" || fail "aucun e-mail pour $address"
# Supprimé seulement maintenant : sans son événement, l'annonce aurait été abandonnée.
curl -fsS -o /dev/null -X DELETE "$EVENTS/events/$small_id" -H "X-Admin-Key: $ADMIN_KEY"

echo "Frontend"
agenda=$(curl -fsS "$WEB/evenements")
grep -q "Agenda" <<<"$agenda" && pass "page Agenda" || fail "page Agenda"
detail=$(curl -fsS "$WEB/evenements/$event_id")
grep -q "Retour à l" <<<"$detail" && pass "page événement" || fail "page événement"

# Seul le cookie de rafraîchissement est présenté, comme par un navigateur dont le jeton d'accès a expiré.
session=$(curl -fsS -X POST "$MEMBERS/auth/login" -H 'Content-Type: application/json' \
  -d '{"email":"demo@agora.test","password":"agora-demo-2026"}')
refresh=$(sed -E 's/.*"refreshToken":"([^"]+)".*/\1/' <<<"$session")
espace=$(curl -fsS -i "$WEB/mon-espace" -H "Cookie: agora_refresh=$refresh")
{ grep -qi '^set-cookie: agora_session=' <<<"$espace" && grep -q "Mes places" <<<"$espace"; } \
  && pass "session expirée rafraîchie par web" || fail "web ne rafraîchit pas la session"

# Un formulaire est soumis comme par un navigateur sans JavaScript : les champs $ACTION_… sont ceux
# que Next.js écrit dans la page pour désigner la Server Action.
admin_token=$(sed -E 's/.*"token":"([^"]+)".*/\1/' <<<"$admin")
submit_event() { # soumet le formulaire de la page $1 avec le jeton $2 et la capacité $3 ; affiche le statut et la redirection
  local form action_id
  form=$(curl -fsS "$WEB$1" -H "Cookie: agora_session=$admin_token")
  action_id=$(sed -nE 's/.*name="\$ACTION_1:0" value="\{&quot;id&quot;:&quot;([0-9a-f]+)&quot;.*/\1/p' <<<"$form")
  curl -s -o /dev/null -w '%{http_code} %{redirect_url}' "$WEB$1" -H "Cookie: agora_session=$2" \
    -F '$ACTION_REF_1=' -F "\$ACTION_1:0={\"id\":\"$action_id\",\"bound\":\"\$@1\"}" -F '$ACTION_1:1=[{}]' \
    -F "eventId=${1##*/}" -F 'title=Test de fumée (web)' -F 'startsAt=2099-07-01T18:30' -F 'endsAt=2099-07-01T19:30' \
    -F 'venue=Salle test' -F 'city=Luxembourg' -F "capacity=$3"
}
created=$(submit_event /admin/nouveau "$admin_token" 1)
web_event_id=$(sed -nE 's|^303 .*/evenements/([0-9a-f]+)$|\1|p' <<<"$created")
[ -n "$web_event_id" ] && pass "événement créé depuis /admin" || fail "création depuis /admin : $created"
web_event=$(curl -fsS "$EVENTS/events/$web_event_id")
updated=$(submit_event "/admin/evenements/$web_event_id" "$admin_token" 2)
refused_update=$(submit_event "/admin/evenements/$web_event_id" "$token" 3)
updated_event=$(curl -fsS "$EVENTS/events/$web_event_id")
curl -fsS -o /dev/null -X DELETE "$EVENTS/events/$web_event_id" -H "X-Admin-Key: $ADMIN_KEY"
grep -q '"startsAt":"2099-07-01T16:30:00Z"' <<<"$web_event" && pass "heure de Luxembourg enregistrée en UTC" || fail "heure : $web_event"
grep -q '"capacity":2,' <<<"$updated_event" && pass "événement modifié depuis /admin" || fail "modification : $updated, $updated_event"
refused=$(submit_event /admin/nouveau "$token" 1)
[ "$refused" = "404 " ] && pass "création refusée à un membre ordinaire : 404" || fail "création par un membre : $refused"
[ "$refused_update" = "404 " ] && pass "modification refusée à un membre ordinaire : 404" || fail "modification par un membre : $refused_update"

echo "Métriques"
metrics=$(curl -fsS "$MEMBERS/metrics")
grep -q 'route="POST /auth/login"' <<<"$metrics" && pass "members mesure ses routes" || fail "métrique de route absente de members"
grep -q '^agora_seats_assigned_total{via="waitlist"}' <<<"$metrics" && pass "members compte les places attribuées" || fail "métrique métier absente de members"
# Prometheus lit les cibles toutes les 15 s : on lui laisse jusqu'à 30 s pour voir les deux services.
for _ in $(seq 30); do
  up=$(curl -fsS "$PROMETHEUS/api/v1/targets" | grep -o '"health":"up"' | wc -l | tr -d ' ') || up=0
  [ "$up" = 2 ] && break
  sleep 1
done
[ "$up" = 2 ] && pass "Prometheus lit events et members" || fail "Prometheus : $up cible(s) joignable(s) sur 2"

echo "Tout est vert."
