<template>
  <a class="cloud-banner" href="https://onkoel.com">
    Koel is now in the cloud.<span class="wide-only"> No server needed.</span>
    Try it free<span class="wide-only"> for 14 days</span> →
  </a>
</template>

<style lang="postcss">
:root {
  --vp-layout-top-height: 36px;
}

.cloud-banner {
  position: fixed;
  top: 0;
  z-index: var(--vp-z-index-layout-top);
  width: 100%;
  height: var(--vp-layout-top-height);
  line-height: var(--vp-layout-top-height);
  text-align: center;
  padding: 0 16px;
  font-size: 14px;
  white-space: nowrap;
  color: #fff;
  background: #be185d;
  transition: background-color 0.25s;

  &:hover {
    background: #db2777;
  }
}

.wide-only {
  display: none;

  @media (min-width: 640px) {
    display: inline;
  }
}
</style>
