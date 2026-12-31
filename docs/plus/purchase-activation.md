---
description: Koel Plus pricing, purchasing, license activation via web or CLI, and deactivation steps.
---

# Purchase & Activation

## Pricing

Set your own price, starting at {{ config.plus.price }}, __one time__: no subscription, no recurring payments, no hidden
fees, and no per-seat costs — I hate that bullshit as much as you do. Pay __once__ for all current _and_ future
updates, forever.

::: tip
If the price is too steep, [let me know](mailto:me@phanan.net), and we can work something out. Current and past
sponsors ❤️ get a discount.
:::

## Purchase

<a data-polar-checkout :href="config.plus.purchaseUrl">Click here</a> to purchase Koel Plus.

## Activation

<UISubjectToChangeNote />

The license key comes by email after purchase. Activate it in the web interface or on the command line.

### Via the Web Interface

1. Log in to Koel as an admin and find the "Upgrade to Plus" button in the bottom-left corner.
   <img src="../assets/img/plus/upgrade-button.webp" class="rounded-md" style="height: 36px" alt="Upgrade to Plus button" />
2. Click it to open the "Koel Plus" dialog:
   <img loading="lazy" src="../assets/img/plus/dialog.webp" class="border-0" style="max-height: 344px" alt="Koel Plus dialog" />
3. Click "I have a license key," enter the key, and click "Activate."
   <img loading="lazy" src="../assets/img/plus/dialog-key.webp" class="border-0" style="max-height: 344px" alt="Koel Plus dialog - Enter key" />
4. If the key is valid, Koel shows a Success message and reloads.

### Via the Command Line

From Koel's folder, run:

```bash
./koel koel:license:activate YOUR_LICENSE_KEY
```

If the key is valid, Koel prints a Success message.

### Verification

Reload the web app and click the <InterfaceIcon :src="iconInfo" /> icon in the bottom-right corner. The About Koel modal
shows the Koel Plus license.

<img loading="lazy" src="../assets/img/plus/about-plus.webp" style="width: 480px" alt="About modal with Plus">

## Deactivation

A license key works on one installation only. Before reinstalling Koel or moving it to another server, **deactivate
the license**:

```bash
./koel koel:license:deactivate
```

Reload Koel, and it reverts to the Community edition. Activate the key again at any time.

<script lang="ts" setup>
import { onMounted } from 'vue'
import iconInfo from '../assets/icons/info.svg'
import config from '../config'

onMounted(() => {
  window.Polar?.EmbedCheckout.init()
})
</script>

<style lang="postcss" module>
ol img {
  margin: 1.2rem 0;
}
</style>
