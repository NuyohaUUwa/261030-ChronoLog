import { getCurrentInstance, onBeforeUnmount } from 'vue';

export interface DebouncedFn<TArgs extends unknown[]> {
  (...args: TArgs): void;
  cancel: () => void;
  flush: () => void;
}

export function useDebouncedFn<TArgs extends unknown[]>(
  fn: (...args: TArgs) => void | Promise<void>,
  delayMs = 300
): DebouncedFn<TArgs> {
  let timer: ReturnType<typeof setTimeout> | undefined;
  let lastArgs: TArgs | null = null;

  const cancel = () => {
    if (timer !== undefined) {
      clearTimeout(timer);
      timer = undefined;
    }
    lastArgs = null;
  };

  const flush = () => {
    if (lastArgs === null) {
      cancel();
      return;
    }
    const argsToRun = lastArgs;
    cancel();
    void fn(...argsToRun);
  };

  const debounced = ((...args: TArgs) => {
    lastArgs = args;
    if (timer !== undefined) {
      clearTimeout(timer);
    }
    timer = setTimeout(() => {
      timer = undefined;
      const argsToRun = lastArgs;
      lastArgs = null;
      if (argsToRun !== null) {
        void fn(...argsToRun);
      }
    }, delayMs);
  }) as DebouncedFn<TArgs>;

  debounced.cancel = cancel;
  debounced.flush = flush;

  if (getCurrentInstance()) {
    onBeforeUnmount(cancel);
  }

  return debounced;
}
