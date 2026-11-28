#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include "libfarmfa.h"

#define PLAYERS 3

#define CHECK(call)                                                      \
    do {                                                                 \
        int ret_ = (call);                                               \
        if (ret_ != 0) {                                                 \
            fprintf(stderr, "%s:%d: %s = %d\n", __FILE__, __LINE__, #call, ret_); \
            return ret_;                                                 \
        }                                                                \
    } while (0)

// Deal a secret to fresh keypairs, then decrypt one Toc as its player.
int main() {
    fm_keypair keys[PLAYERS];
    char recipient[16];

    fm_dealer_t dealer;
    CHECK(fm_dealer_init(&dealer));

    for (int i = 0; i < PLAYERS; i++) {
        CHECK(fm_player_create_key(&keys[i]));
        snprintf(recipient, sizeof recipient, "player_%d", i);
        CHECK(fm_dealer_add_player(dealer, recipient, keys[i].public_key));
    }

    CHECK(fm_dealer_set_note(dealer, "testing FFI integration"));
    CHECK(fm_dealer_set_secret(dealer, "HXDMVJECJJWSRB3HWIZR4IFUGFTMXBOZ"));
    CHECK(fm_dealer_set_threshold(dealer, 2));

    fm_encrypted_tocs tocs;
    if (fm_dealer_create_tocs(dealer, &tocs) != 0) {
        char *errors;
        fm_dealer_get_errors(dealer, &errors);
        fprintf(stderr, "failed to create Tocs: %s\n", errors);
        fm_string_free(errors);
        return 1;
    }

    // No errors so far: get_errors returns NULL
    char *errors;
    fm_dealer_get_errors(dealer, &errors);
    if (errors != NULL) {
        fprintf(stderr, "unexpected errors: %s\n", errors);
        return 1;
    }

    fm_player_t player;
    CHECK(fm_player_init(&player));
    CHECK(fm_player_load_identity(player, keys[0].private_key));

    int decrypted = 0;
    for (size_t i = 0; i < tocs.length; i++) {
        if (strcmp(tocs.items[i].recipient, "player_0") != 0) continue;

        char *toc;
        CHECK(fm_player_decrypt(player, tocs.items[i].encrypted_toc, &toc));
        printf("player_0 decrypted: %s", toc);
        decrypted = strstr(toc, "\"group_threshold\":2") != NULL;
        fm_string_free(toc);
    }

    fm_player_free(player);
    fm_encrypted_tocs_free(&tocs);
    fm_dealer_free(dealer);
    for (int i = 0; i < PLAYERS; i++) fm_player_keypair_free(&keys[i]);

    if (!decrypted) {
        fprintf(stderr, "player_0 could not decrypt their Toc\n");
        return 1;
    }
    return 0;
}
