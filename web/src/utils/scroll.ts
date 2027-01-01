/**
 * Pin a scroll container to its bottom, reliably.
 *
 * A single `el.scrollTop = el.scrollHeight` is not enough for the log /
 * RCON views: their lines use `content-visibility: auto` with an
 * estimated intrinsic size, so off-screen wrapped lines are guessed
 * shorter than they really are. Jumping to the estimated bottom makes
 * the browser render the lines near there at their true height,
 * `scrollHeight` grows, and the view lands short of the real bottom —
 * the "回到底部" button then appears to do nothing, and the scroll
 * handler marks the tail as paused so live lines stop following.
 *
 * So keep re-pinning once per frame until the distance to the bottom
 * is ~0 AND the height has stopped changing for a couple of frames
 * (new SSE lines arriving mid-pin simply extend the loop, which is
 * exactly the follow behaviour we want). Bounded so a pathological
 * stream cannot pin forever; the next flush re-pins anyway.
 */
export function distanceToBottom(el: HTMLElement): number {
  return el.scrollHeight - el.scrollTop - el.clientHeight
}

function nextFrame(): Promise<void> {
  return new Promise((resolve) => {
    let done = false
    const finish = () => {
      if (!done) {
        done = true
        resolve()
      }
    }
    // rAF is paused in background tabs; the timeout keeps the pin
    // making progress there instead of hanging forever.
    if (typeof requestAnimationFrame === 'function') {
      requestAnimationFrame(finish)
    }
    window.setTimeout(finish, 50)
  })
}

export async function pinToBottom(
  el: HTMLElement,
  isCancelled: () => boolean = () => false,
): Promise<boolean> {
  let lastHeight = -1
  let stableFrames = 0
  for (let attempt = 0; attempt < 90; attempt++) {
    if (isCancelled()) return false
    el.scrollTop = el.scrollHeight
    await nextFrame()
    if (isCancelled()) return false
    if (distanceToBottom(el) <= 2) {
      if (el.scrollHeight === lastHeight) {
        stableFrames += 1
        if (stableFrames >= 2) return true
      } else {
        stableFrames = 0
      }
    } else {
      stableFrames = 0
    }
    lastHeight = el.scrollHeight
  }
  el.scrollTop = el.scrollHeight
  return distanceToBottom(el) <= 2
}
