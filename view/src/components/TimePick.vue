<template>
    <div class="border p-3 bg-white rounded-lg shadow-xl">
        <div class="flex">
            <select :value="hour" @change="$emit('update:hour', ($event.target as HTMLSelectElement).value)" name="hours"
                class="bg-transparent text-xl appearance-none outline-none mr-2">
                <option v-for="n in 12" :key="n" :value="String(n)">{{ n }}</option>
            </select>
            <span class="text-xl mr-2">:</span>
            <select :value="minute" @change="$emit('update:minute', ($event.target as HTMLSelectElement).value)" name="minutes"
                class="bg-transparent text-xl appearance-none outline-none mr-2">
                <option value="0">00</option>
                <option v-for="n in 59" :key="n" :value="String(n)">{{ String(n).padStart(2, "0") }}</option>
            </select>
            <select :value="apm" @change="$emit('update:apm', ($event.target as HTMLSelectElement).value)" name="ampm"
                class="bg-transparent text-xl appearance-none outline-none">
                <option value="am">AM</option>
                <option value="pm">PM</option>
            </select>
        </div>
    </div>
</template>

<script setup lang="ts">
defineProps({
    hour: { type: String, default: "12" },
    minute: { type: String, default: "0" },
    apm: { type: String, default: "am" },
});
defineEmits(["update:hour", "update:minute", "update:apm"]);
</script>
