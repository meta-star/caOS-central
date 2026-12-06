<template>
    <canvas ref="canvas" width="750" height="750" style="background-color: #ffffff"></canvas>
</template>

<script setup lang="ts">
import { ref, onMounted, onBeforeUnmount } from "vue";

const canvas = ref<HTMLCanvasElement | null>(null);
let timer: ReturnType<typeof setInterval> | null = null;

onMounted(() => {
    if (!canvas.value) return;
    const ctx = canvas.value.getContext("2d");
    if (!ctx) return;
    let radius = canvas.value.height / 2;
    ctx.translate(radius, radius);
    radius = radius * 0.9;

    const drawFace = () => {
        ctx.beginPath();
        ctx.arc(0, 0, radius, 0, 2 * Math.PI);
        ctx.fillStyle = "white";
        ctx.fill();

        const grad = ctx.createRadialGradient(0, 0, radius * 0.95, 0, 0, radius * 1.05);
        grad.addColorStop(0, "#333");
        ctx.strokeStyle = grad;
        ctx.lineWidth = radius * 0.1;
        ctx.stroke();

        ctx.beginPath();
        ctx.arc(0, 0, radius * 0.08, 0, 2 * Math.PI);
        ctx.fillStyle = "#333";
        ctx.fill();
    };

    const drawNumbers = () => {
        ctx.font = radius * 0.15 + "px arial";
        ctx.textBaseline = "middle";
        ctx.textAlign = "center";
        for (let num = 1; num < 13; num++) {
            const ang = (num * Math.PI) / 6;
            ctx.rotate(ang);
            ctx.translate(0, -radius * 0.85);
            ctx.rotate(-ang);
            ctx.fillText(num.toString(), 0, 0);
            ctx.rotate(ang);
            ctx.translate(0, radius * 0.85);
            ctx.rotate(-ang);
        }
    };

    const drawHand = (pos: number, length: number, width: number) => {
        ctx.beginPath();
        ctx.lineWidth = width;
        ctx.lineCap = "round";
        ctx.moveTo(0, 0);
        ctx.rotate(pos);
        ctx.lineTo(0, -length);
        ctx.stroke();
        ctx.rotate(-pos);
    };

    const drawTime = () => {
        const now = new Date();
        let hour = now.getHours() % 12;
        let minute = now.getMinutes();
        const second = now.getSeconds();
        hour = (hour * Math.PI) / 6 + (minute * Math.PI) / (6 * 60) + (second * Math.PI) / (360 * 60);
        drawHand(hour, radius * 0.5, radius * 0.07);
        minute = (minute * Math.PI) / 30 + (second * Math.PI) / (30 * 60);
        drawHand(minute, radius * 0.8, radius * 0.07);
        const sec = (second * Math.PI) / 30;
        drawHand(sec, radius * 0.9, radius * 0.02);
    };

    const drawClock = () => {
        drawFace();
        drawNumbers();
        drawTime();
    };

    drawClock();
    timer = setInterval(drawClock, 1000);
});

onBeforeUnmount(() => {
    if (timer !== null) clearInterval(timer);
});
</script>
