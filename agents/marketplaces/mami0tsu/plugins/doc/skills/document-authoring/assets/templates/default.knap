# {{ title | escape_md }}

{% for section in sections %}
{% if section.heading %}
## {{ section.heading | escape_md }}

{% endif %}
{% for block in section.blocks %}
{% if block.kind == "paragraph" %}
{{ block.text }}
{% elseif block.kind == "unordered-list" %}
{% for item in block.items %}- {{ item }}{% endfor %}
{% elseif block.kind == "ordered-list" %}
{% for item in block.items %}{{ loop.index }}. {{ item }}{% endfor %}
{% elseif block.kind == "checklist" %}
{% for item in block.items %}{% if item.checked %}- [x]{% else %}- [ ]{% endif %} {{ item.text }}{% endfor %}
{% elseif block.kind == "table" %}
{{ block.rows | table:block.headers }}
{% elseif block.kind == "code" or block.kind == "diagram" %}
{% set fence = block.source | code_block | split:"\n" | first %}
{{ fence }}{% if block.kind == "diagram" %}mermaid{% else %}{{ block.language }}{% endif %}
{{ block.source | replace:"/\n$/":"" }}
{{ fence }}
{% elseif block.kind == "chart" or block.kind == "screenshot" or block.kind == "image" %}
![{{ block.alt | escape_md }}]({{ block.path }})
{% endif %}
{% if (block.kind == "diagram" or block.kind == "chart" or block.kind == "screenshot" or block.kind == "image") and block.caption %}

{{ block.caption }}
{% endif %}
{% if not loop.last %}

{% endif %}
{% endfor %}
{% if not loop.last %}

{% endif %}
{% endfor %}
