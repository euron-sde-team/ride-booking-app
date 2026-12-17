#!/usr/bin/env bash
# e2e.sh – full-flow verification against a running backend on :8080.
# Requires: the backend running with the DB up (make up + run-backend).
set -euo pipefail
BASE=http://localhost:8080
PASS=0; FAIL=0

check() { # check <label> <expected> <actual>
  if [ "$2" = "$3" ]; then PASS=$((PASS+1)); echo "  ok   $1"; else FAIL=$((FAIL+1)); echo "  FAIL $1 (expected $2, got $3)"; fi
}

jsonget() { python3 -c "import json,sys;d=json.load(sys.stdin);
import functools
def dig(o,path):
    for p in path.split('.'):
        if p.isdigit(): o=o[int(p)]
        else: o=o.get(p) if isinstance(o,dict) else None
    return o
print(dig(d,'$1'))"; }

login() { curl -s -X POST $BASE/api/auth/login -H 'Content-Type: application/json' \
  -d "{\"email\":\"$1\",\"password\":\"password123\"}" | jsonget token; }

echo "== login =="
RIDER=$(login rider@goroute.local)
DRIVER=$(login driver@goroute.local)
check "rider login" "true" "$([ ${#RIDER} -gt 20 ] && echo true || echo false)"
check "driver login" "true" "$([ ${#DRIVER} -gt 20 ] && echo true || echo false)"

echo "== estimate =="
EST=$(curl -s -X POST $BASE/api/rides/estimate -H "Authorization: Bearer $RIDER" -H 'Content-Type: application/json' \
  -d '{"pickup_lat":40.7580,"pickup_lon":-73.9855,"pickup_address":"Times Square","dropoff_lat":40.7431,"dropoff_lon":-73.9712,"dropoff_address":"Empire State"}')
FARE=$(echo "$EST" | jsonget fare_cents)
check "estimate fare >= 500" "true" "$([ "$FARE" -ge 500 ] && echo true || echo false)"

echo "== driver goes online and moves near pickup =="
curl -s -X POST $BASE/api/driver/online -H "Authorization: Bearer $DRIVER" -H 'Content-Type: application/json' -d '{"online":true}' > /dev/null
curl -s -X POST $BASE/api/driver/location -H "Authorization: Bearer $DRIVER" -H 'Content-Type: application/json' -d '{"lat":40.7600,"lon":-73.9850}' > /dev/null
check "location update" "updated" "$(curl -s -X POST $BASE/api/driver/location -H "Authorization: Bearer $DRIVER" -H 'Content-Type: application/json' -d '{"lat":40.7590,"lon":-73.9840}' | jsonget status)"

echo "== rider requests a ride =="
RIDE=$(curl -s -X POST $BASE/api/rides -H "Authorization: Bearer $RIDER" -H 'Content-Type: application/json' \
  -d '{"pickup_lat":40.7580,"pickup_lon":-73.9855,"pickup_address":"Times Square","dropoff_lat":40.7431,"dropoff_lon":-73.9712,"dropoff_address":"Empire State Building"}')
RIDE_ID=$(echo "$RIDE" | jsonget id)
STATUS=$(echo "$RIDE" | jsonget status)
check "ride auto-assigned (accepted)" "accepted" "$STATUS"

echo "== rider cannot have two open rides =="
check "second ride conflict" "409" "$(curl -s -o /dev/null -w '%{http_code}' -X POST $BASE/api/rides -H "Authorization: Bearer $RIDER" -H 'Content-Type: application/json' \
  -d '{"pickup_lat":40.7580,"pickup_lon":-73.9855,"pickup_address":"A","dropoff_lat":40.7431,"dropoff_lon":-73.9712,"dropoff_address":"B"}')"

echo "== driver flow: arrived -> ongoing -> completed =="
for ST in arrived ongoing completed; do
  S=$(curl -s -X PATCH $BASE/api/rides/$RIDE_ID/status -H "Authorization: Bearer $DRIVER" -H 'Content-Type: application/json' -d "{\"status\":\"$ST\"}" | jsonget status)
  check "transition to $ST" "$ST" "$S"
done

echo "== illegal transition rejected =="
check "completed->ongoing 422" "422" "$(curl -s -o /dev/null -w '%{http_code}' -X PATCH $BASE/api/rides/$RIDE_ID/status -H "Authorization: Bearer $DRIVER" -H 'Content-Type: application/json' -d '{"status":"ongoing"}')"

echo "== rider rates driver =="
check "rate ok" "rated" "$(curl -s -X POST $BASE/api/rides/$RIDE_ID/rate -H "Authorization: Bearer $RIDER" -H 'Content-Type: application/json' -d '{"score":5,"comment":"Great ride!"}' | jsonget status)"

echo "== events log =="
EV=$(curl -s $BASE/api/rides/$RIDE_ID/events -H "Authorization: Bearer $RIDER")
check "5 events logged" "5" "$(echo "$EV" | python3 -c 'import json,sys;print(len(json.load(sys.stdin)))')"

echo "== driver earnings =="
EARN=$(curl -s $BASE/api/driver/earnings -H "Authorization: Bearer $DRIVER")
check "1 completed ride" "1" "$(echo "$EARN" | jsonget rides_completed)"
TOT=$(echo "$EARN" | jsonget total_cents)
check "earnings positive" "true" "$([ "$TOT" -gt 0 ] && echo true || echo false)"

echo "== driver lists history, rider lists history =="
check "driver sees 1 ride" "1" "$(curl -s $BASE/api/driver/rides -H "Authorization: Bearer $DRIVER" | python3 -c 'import json,sys;print(len(json.load(sys.stdin)))')"
check "rider sees 1 ride" "1" "$(curl -s $BASE/api/rides -H "Authorization: Bearer $RIDER" | python3 -c 'import json,sys;print(len(json.load(sys.stdin)))')"

echo "== rider cannot act as driver =="
check "rider on driver endpoint 403" "403" "$(curl -s -o /dev/null -w '%{http_code}' $BASE/api/driver/incoming -H "Authorization: Bearer $RIDER")"

echo
echo "RESULT: $PASS passed, $FAIL failed"
[ "$FAIL" -eq 0 ]