#define _GNU_SOURCE
#include <errno.h>
#include <signal.h>
#include <stdint.h>
#include <string.h>
#include <sys/syscall.h>
#include <unistd.h>

struct kernel_sigaction {
  void (*sa_handler_fn)(int);
  unsigned long sa_flags;
#if defined(__x86_64__)
  void (*sa_restorer)(void);
#endif
  sigset_t sa_mask;
};

#if defined(__x86_64__)
__attribute__((naked)) static void default_restorer(void) {
  __asm__ volatile(
      "mov $15, %rax\n"  // syscall: rt_sigreturn
      "syscall\n"
  );
}
#endif

int crashtracker_sigaction_fallback(int sig, const struct sigaction *act, struct sigaction *oact) {
  struct kernel_sigaction kact;
  struct kernel_sigaction koact;
  struct kernel_sigaction *kactp = NULL;
  struct kernel_sigaction *koactp = NULL;

  if (act) {
    kact.sa_handler_fn = act->sa_handler;
    kact.sa_flags = (unsigned long)act->sa_flags;
    kact.sa_mask = act->sa_mask;
#if defined(__x86_64__)
    kact.sa_flags |= SA_RESTORER;
    kact.sa_restorer = default_restorer;
#endif
    kactp = &kact;
  }

  if (oact)
    koactp = &koact;

  long ret = syscall(SYS_rt_sigaction, sig, kactp, koactp, _NSIG / 8);

  if (ret < 0) {
    errno = (int)-ret;
    return -1;
  }

  if (oact && koactp) {
    oact->sa_handler = koact.sa_handler_fn;
    oact->sa_flags = (int)koact.sa_flags;
    oact->sa_mask = koact.sa_mask;
  }

  return 0;
}
