# try

Execute code that might error, with optional error handling.

## Syntax

```duso
try
  // statements that might error
catch (error_var)
  // handle error
end
```

## Description

The `try` block executes statements. If an error occurs, execution jumps to the `catch` block (if present) with an [`error`](/docs/reference/error.md) value. Without `catch`, errors propagate up to the caller.

## Examples

Catching and handling errors:

```duso
try
  data = load("config.json")
  print("Loaded successfully")
catch (e)
  print("Failed to load: " + e)
  data = {}
end
```

Graceful degradation:

```duso
try
  response = make_api_call()
  result = parse_json(response)
catch (e)
  print("API error: " + e)
  result = {status = "offline"}
end

print(result)
```

Nested try blocks:

```duso
try
  file = load("data.txt")
  try
    data = parse_json(file)
  catch (parse_error)
    print("JSON parse error: " + parse_error)
  end
catch (file_error)
  print("File load error: " + file_error)
end
```

## Error Variable

The variable name in `catch (error_var)` receives an [`error`](/docs/reference/error.md) value. Its `.message` is the thrown value and its `.stack` is the formatted stack trace:

```duso
try
  result = 1 / 0
catch (err)
  print(type(err))    // "error"
  print(err.message)  // "division by zero"
end
```

## See Also

- [catch](/docs/reference/catch.md) - Handle errors
- [throw](/docs/reference/throw.md) - Raise an error
