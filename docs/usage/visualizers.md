---
description: Koel's visualizers, including projectM, which plays imported MilkDrop presets.
---

# Visualizers

Click the bolt icon in the footer, or press <kbd>v</kbd>, to open the visualizer. Hover over it for its controls, and
pick a visualizer from the dropdown at the bottom right. Double-click for full screen.

Visualizers pause and resume with the music.

## MilkDrop Presets

The **projectM (MilkDrop)** visualizer plays MilkDrop presets, the `.milk` files made popular by Winamp. Koel ships
with none.

<CaptionedImage :src="projectm" alt="The projectM visualizer playing a MilkDrop preset in Koel">Urchin Kali Mod preset from projectM</CaptionedImage>

To add presets:

1. Download some, such as the [Cream of the Crop](https://github.com/projectM-visualizer/presets-cream-of-the-crop)
   pack.
2. With projectM selected, choose **Manage presets…** from the preset dropdown next to the visualizer picker.
3. Click **Import** and pick one or more `.milk` files.

The same dropdown picks a preset, or **Random** for a new one every 30 seconds. **Manage presets…** also searches,
applies, and deletes presets.

Presets are saved in the browser only. They don't follow you to other browsers or devices, and clearing the browser's
site data removes them.

<script lang="ts" setup>
import projectm from '../assets/img/interface/visualizer-projectm.avif'
</script>
