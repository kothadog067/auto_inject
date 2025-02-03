import fs from "node:fs";

if (process.env.DD_INJECTION_ENABLED != "tracer") {
    console.log("missing-env");
    process.exit();
}

const files = fs.readdirSync(`/proc/${process.pid}/fd/`);

try {
    for (let i = 0; i < files.length; i++) {

        let fname = `/proc/${process.pid}/fd/${files[i]}`;
        let linkName = "";
        try {
            linkName = fs.readlinkSync(fname);
        } catch {
            continue; // skipping because this is not a symlink
        }

        if (linkName.indexOf(process.env.MEMFD_LANGUAGE_DETECT_FILENAME) === -1) {
            continue;
        }

        console.log(fs.readFileSync(fname).toString());
        process.exit();
    }
} catch (err) {
    console.log("error", err);
}

console.log("memfd-file-not-found");
