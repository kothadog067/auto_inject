#pragma once

#include <signal.h>

int crashtracker_sigaction_fallback(int sig, const struct sigaction *act, struct sigaction *oldact);
