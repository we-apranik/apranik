<template>
  <div class="ap-home ap-doors">
    <section><div class="wrap">
      <p class="eyebrow">Contribute</p>
      <h1>How do you want to take part?</h1>
      <p class="sub">Pick your path. Each one has its own guide.</p>
      <div class="doors">
        <a class="door" :href="withBase('/contribute/build-with/')">
          <div class="ic"><svg viewBox="0 0 24 24"><path d="M8 7 3 12l5 5M16 7l5 5-5 5"/></svg></div>
          <h2>Build with Apranik</h2>
          <p>Found a new way through? Add it as a module, or help build and review the core.</p>
          <p class="for"><b>For</b> researchers and core contributors</p>
          <span class="go">Start building with it <i aria-hidden="true">→</i></span>
        </a>
        <a class="door" :href="withBase('/contribute/build-on/')">
          <div class="ic"><svg viewBox="0 0 24 24"><path d="m12 3 9 5-9 5-9-5 9-5ZM3 13l9 5 9-5"/></svg></div>
          <h2>Build on Apranik</h2>
          <p>Run Apranik inside your client app or server panel, and control it while it runs.</p>
          <p class="for"><b>For</b> client and panel developers</p>
          <span class="go">Start building on it <i aria-hidden="true">→</i></span>
        </a>
      </div>
      <a class="safety" :href="withBase('/contribute/build-with/safety/')">
        <div class="ic"><svg viewBox="0 0 24 24"><path d="m12 3 8 3v6c0 5-3.5 8-8 9-4.5-1-8-4-8-9V6l8-3Z"/></svg></div>
        <span><b>Where circumvention is illegal, contributing can put you at risk.</b>
          Read Contribute safely before your first commit.</span>
        <i aria-hidden="true">→</i>
      </a>
    </div></section>
  </div>
</template>

<script setup>
import { withBase } from "vitepress";
</script>
