# 0065. Watch-together invites ride on recommendations, and a client without a live stream polls

- Status: Accepted
- Date: 2026-12-11

## Context
A Roku viewer cannot hold a server-sent event stream open (ADR 0011), and has no way to type a long room id. Web shares a room by link. Roku needs a way in that works with a remote.

## Decision
- An invite is a recommendation with a `partyId`. The sender picks a user from the same list Recommend uses. The invite shows on the recipient's Home row "Recommended to you", and opening it joins the room.
- The invite follows the recommendation rules: the recipient must see the item and accept recommendations, the sender has the same daily limit, and the recipient can dismiss it.
- An invite drops out of the row when its room is gone. A watched item stays, because the room is the reason to open it.
- A client that cannot stream calls `GET /parties/{id}/state` every 3 seconds. Each call counts as being in the room for 30 seconds, the same as a stream beat. `DELETE /parties/{id}/state` leaves.
- Join codes are not built. One list of people serves Recommend and invite.

## Consequences
- No new table. One column, `recommendations.party_id`.
- Invites and recommendations share one row, one dismiss, one daily limit.
- A polling client sees a change up to 3 seconds late. A streaming client is unchanged.
- A viewer cannot join a room by typing a code. Someone must invite them or share the web link.
