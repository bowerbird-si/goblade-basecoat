# Reference outputs

The render cases come from oxblade-basecoat 0.6.0 at ce6d91398950be2d591ff00767debed3b83558a9 (MIT).
Each JSON line records a template, its input map, and the result of rendering it with
the default registration and an empty memory loader. A null HTML result means the
reference rejected the input. The tests compare the returned bytes or require a render error.

The asset manifest records SHA-256 and SHA-384 SRI for each file under resources/assets.
The upstream files come from basecoat-css 1.3.0. The two companion scripts are from the
same oxblade-basecoat revision as the rendering cases.
