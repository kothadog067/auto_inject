#include <stdbool.h>

#include "libinject.h"

#include "pb.h"
#include "pb_decode.h"

#include "configurable_list.pb.h"

typedef struct ssi_rules_t
{
    buf_t buffer;
    Fallback fallback;
    pb_istream_t allow_list;
    pb_istream_t deny_list;
} ssi_rules_t;

typedef struct process_properties_t
{
    // Concatenated argv array with space as separators.
    buf_t cmdline;
    // Absolute path to the executable
    buf_t exe;
} process_properties_t;

bool capture_message_substream(pb_istream_t *stream, pb_istream_t *substream)
{
    uint32_t size;
    if (!pb_decode_varint32(stream, &size))
        return false;

    *substream = *stream;
    if (substream->bytes_left < size)
        PB_RETURN_ERROR(stream, "parent stream too short");
    substream->bytes_left = (size_t)size;
    stream->state = (pb_byte_t *)stream->state + size;
    stream->bytes_left -= (size_t)size;
    return true;
}

bool list_decode_callback(pb_istream_t *stream, const pb_field_t *field, void **arg)
{
    ssi_rules_t *rules = *(ssi_rules_t **)arg;
    switch (field->tag)
    {
    case Rules_allow_tag:
        if (!capture_message_substream(stream, &rules->allow_list))
        {
            return false;
        }
        break;
    case Rules_deny_tag:
        if (!capture_message_substream(stream, &rules->deny_list))
        {
            return false;
        }
        break;
    }
    return true;
}

int parse_top_level_rules(ssi_rules_t *rules)
{
    pb_istream_t stream = pb_istream_from_buffer((const pb_byte_t *)rules->buffer.data, rules->buffer.len);
    Rules rules_pb = Rules_init_default;

    pb_callback_t list_decode = {0};
    list_decode.funcs.decode = list_decode_callback;
    list_decode.arg = (void *)rules;

    rules_pb.allow = list_decode;
    rules_pb.deny = list_decode;

    if (!pb_decode(&stream, Rules_fields, &rules_pb))
    {
        return -1;
    }
    return 0;
}



// static void is_injection_enabled(ssi_rules_t ssi_rules)
// {
// }
